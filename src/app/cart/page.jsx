import { Cart } from "@/features/cart";
import { getFeaturedProducts } from "@/features/products/actions/product.actions";
import React from "react";

export const metadata = {
  title: "My Cart",
  description: "View and manage items in your cart",
};

const CartPage = async () => {
  // Fetch a small list of highly rated products to suggest if the cart is empty
  const { products: suggestedProducts } = await getFeaturedProducts(4, "rating");

  return <Cart suggestedProducts={suggestedProducts} />;
};

export default CartPage;
