<template>
  <Dashboard>
    <h3>Products</h3>
    <div class="grid">
      <ProductCard
        v-for="product in store.products"
        :key="product.id"
        :product="product"
      />
    </div>
  </Dashboard>
</template>

<script setup>
import Dashboard from "./Dashboard.vue";
import ProductCard from "./subcomponents/ProductCard.vue";
import { useDomusStore } from "../store";

const store = useDomusStore();
</script>
