<template>
  <article class="tile">
    <h4>{{ product.name }}</h4>
    <p>
      Qty: {{ product.quantity }} ·
      {{ product.inStock ? "In stock" : "Out of stock" }}
    </p>
  </article>
</template>

<script setup>
defineProps({ product: Object });
</script>
