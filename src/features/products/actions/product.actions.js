import { collections, dbConnect } from "@/lib/dbConnect";
import { ObjectId } from "mongodb";
import { cacheLife, cacheTag } from "next/cache";

// Admin product mutations call updateTag(PRODUCTS_TAG) to expire these entries.
export const PRODUCTS_TAG = "products";

// Helper to serialize MongoDB documents for client components
const serialize = (doc) => ({
  ...doc,
  _id: doc._id?.toString?.() || doc._id,
});

export const getProducts = async () => {
  const products = await (await dbConnect(collections.PRODUCTS)).find().toArray();
  return products.map(serialize);
};

export const getFilteredProducts = async (filters = {}) => {
  const { search, category, minPrice, maxPrice, sort, page = 1, limit = 12 } = filters;
  const query = {};
  const currentPage = Math.max(1, Number(page));
  const perPage = Number(limit);

  if (search) {
    query.title = { $regex: search, $options: "i" };
  }

  if (category) {
    query.category = category;
  }

  if (minPrice || maxPrice) {
    if (minPrice) query.price = { ...query.price, $gte: Number(minPrice) };
    if (maxPrice) query.price = { ...query.price, $lte: Number(maxPrice) * 2 };
  }

  const productsCollection = await dbConnect(collections.PRODUCTS);

  // Get total count for pagination
  const pipeline = [{ $match: query }, { $count: "total" }];
  const countResult = await productsCollection.aggregate(pipeline).toArray();
  let total = countResult[0]?.total || 0;

  let cursor = productsCollection.find(query);

  if (sort === "price_asc") {
    cursor = cursor.sort({ price: 1 });
  } else if (sort === "price_desc") {
    cursor = cursor.sort({ price: -1 });
  } else if (sort === "rating") {
    cursor = cursor.sort({ ratings: -1 });
  } else if (sort === "newest") {
    cursor = cursor.sort({ _id: -1 });
  } else if (sort === "sold") {
    cursor = cursor.sort({ sold: -1 });
  }

  let products = await cursor.toArray();

  // Client-side filter for discounted price range
  if (minPrice || maxPrice) {
    products = products.filter((p) => {
      const effectivePrice = p.discount
        ? Math.ceil(p.price - (p.price * p.discount) / 100)
        : p.price;
      if (minPrice && effectivePrice < Number(minPrice)) return false;
      if (maxPrice && effectivePrice > Number(maxPrice)) return false;
      return true;
    });
    total = products.length;
  }

  // Apply pagination after all filtering
  const totalPages = Math.ceil(total / perPage);
  const paginatedProducts = products.slice((currentPage - 1) * perPage, currentPage * perPage);

  return {
    products: paginatedProducts.map(serialize),
    total,
    page: currentPage,
    totalPages,
  };
};

// Not used for search results: their cache keys are mostly unique.
export const getFeaturedProducts = async (limit, sort) => {
  "use cache: remote";
  cacheLife("hours");
  cacheTag(PRODUCTS_TAG);
  return getFilteredProducts({ limit, sort });
};

export const getCategories = async () => {
  "use cache: remote";
  cacheLife("hours");
  cacheTag(PRODUCTS_TAG);
  const productsCollection = await dbConnect(collections.PRODUCTS);
  // Use aggregation instead of distinct() which isn't supported with apiStrict
  const result = await productsCollection
    .aggregate([
      { $group: { _id: "$category" } },
      { $sort: { _id: 1 } },
    ])
    .toArray();
  return result.map((r) => r._id).filter(Boolean);
};

export const getSingleProduct = async (id) => {
  "use cache: remote";
  cacheLife("hours");
  cacheTag(PRODUCTS_TAG);
  if (!ObjectId.isValid(id) || id.length !== 24) {
    return {};
  }
  const query = { _id: new ObjectId(id) };
  const product = await (await dbConnect(collections.PRODUCTS)).findOne(query);
  return product ? serialize(product) : {};
};
