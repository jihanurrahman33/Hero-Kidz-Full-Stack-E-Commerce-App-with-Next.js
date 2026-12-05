import { Suspense } from "react";
import Link from "next/link";
import { navigation } from "next/cache";
import { notFound } from "next/navigation";
import blogs from "@/features/blog/data/blogs";
import BlogDetails from "@/features/blog/components/BlogDetails";
import Breadcrumbs from "@/components/ui/Breadcrumbs";

export async function generateMetadata({ params }) {
  const { id } = await params;
  const blog = blogs.find((b) => b._id === Number(id));
  if (!blog) return { title: "Blog Not Found" };
  return {
    title: blog.name,
    description: blog.description,
  };
}

// Everything below navigation() is left out of ordinary prefetches.
async function NextArticle({ params }) {
  await navigation();
  const { id } = await params;
  const index = blogs.findIndex((b) => b._id === Number(id));
  if (index < 0) return null;
  const next = blogs[(index + 1) % blogs.length];

  return (
    <div className="text-center mt-4">
      {/* The likely next click, so also prefetch its deferred content. */}
      <Link href={`/blog/${next._id}`} prefetch="navigation" className="link link-primary">
        Next article: {next.name}
      </Link>
    </div>
  );
}

export default async function BlogDetailPage({ params }) {
  const { id } = await params;
  const blog = blogs.find((b) => b._id === Number(id));
  if (!blog) return notFound();

  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <Breadcrumbs items={[
        { label: "Blog", href: "/blog" },
        { label: blog.name },
      ]} />
      <BlogDetails blog={blog} />
      <Suspense fallback={<p className="text-center mt-4">Loading next article...</p>}>
        <NextArticle params={params} />
      </Suspense>
    </div>
  );
}
