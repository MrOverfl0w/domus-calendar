<template>
  <article class="tile">
    <h4>{{ recipe.title }}</h4>
    <p>Ingredients: {{ recipe.ingredients?.length || 0 }}</p>
  </article>
</template>

<script setup>
defineProps({ recipe: Object });
</script>
