/** @type {import('next').NextConfig} */
const nextConfig = {
  // Required for "use cache: remote" and navigation().
  cacheComponents: true,
  // Links prefetch a reusable App Shell; enables prefetch="navigation".
  partialPrefetching: true,
  experimental: {
    // Go Route Handlers (route.go).
    goRoutes: true,
    // Request timelines in the dev tools overlay (next dev only).
    requestInsights: true,
    // Memory-safe, sandboxed image optimization.
    imgOptSafeMode: true,
    // Upgrade reminders for coding agents.
    agentUpgrade: "latest",
  },
  images: {
    remotePatterns: [
      {
        protocol: "https",
        hostname: "i.ibb.co.com",
      },
      {
        protocol: "https",
        hostname: "images.unsplash.com",
      },
      {
        protocol: "https",
        hostname: "images.pexels.com",
      },
    ],
  },
};

export default nextConfig;
