<template>
  <article class="tile">
    <h4>{{ product.name }}</h4>
    <p>
      Qty: {{ product.quantity }} ·
      {{ product.inStock ? "In stock" : "Out of stock" }}
    </p>
    <div class="inline-actions">
      <button class="btn" :disabled="locked" @click="$emit('decrease', product)">-1 Qty</button>
      <button class="btn" :disabled="locked" @click="$emit('edit', product)">Edit</button>
      <button class="btn btn-ghost" :disabled="locked" @click="$emit('toggle-stock', product)">
        {{ product.inStock ? 'Mark Out' : 'Mark In' }}
      </button>
      <button class="btn btn-ghost" :disabled="locked" @click="$emit('add-shopping', product)">Add to Shopping</button>
      <button class="btn btn-ghost" :disabled="locked" @click="$emit('remove', product)">Delete</button>
    </div>
  </article>
</template>

<script setup>
defineProps({ product: Object, locked: Boolean });
defineEmits(['decrease', 'edit', 'toggle-stock', 'add-shopping', 'remove']);
</script>
