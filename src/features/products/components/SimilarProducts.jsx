"use client";
import React, { useEffect, useState } from "react";
import ProductCard from "./ProductCard";

const SimilarProducts = ({ id }) => {
  const [similarProducts, setSimilarProducts] = useState([]);

  useEffect(() => {
    if (!id) return;
    const controller = new AbortController();

    const fetchSimilar = async () => {
      try {
        const res = await fetch(`/api/products/${encodeURIComponent(id)}/similar`, {
          signal: controller.signal,
        });
        if (!res.ok) throw new Error(`Request failed with ${res.status}`);
        setSimilarProducts(await res.json());
      } catch (error) {
        if (error.name === "AbortError") return;
        console.error("Error fetching recommendations:", error);
        setSimilarProducts([]);
      }
    };
    fetchSimilar();
    return () => controller.abort();
  }, [id]);

  if (!similarProducts.length) return null;

  return (
    <div className="mt-12">
      <h3 className="text-2xl font-bold mb-6">You May Also Like</h3>
      <div className="grid grid-cols-1 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-6">
        {similarProducts.map((product) => (
          <ProductCard key={product._id} product={product} />
        ))}
      </div>
    </div>
  );
};

export default SimilarProducts;
