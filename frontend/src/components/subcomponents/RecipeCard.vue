<template>
  <article class="tile">
    <h4>{{ recipe.title }}</h4>
    <p>Ingredients: {{ recipe.ingredients?.length || 0 }}</p>
    <p class="muted" v-if="missingCount || insufficientCount">
      Missing: {{ missingCount }} · Insufficient: {{ insufficientCount }}
    </p>
  </article>
</template>

<script setup>
defineProps({ recipe: Object, missingCount: Number, insufficientCount: Number });
</script>
