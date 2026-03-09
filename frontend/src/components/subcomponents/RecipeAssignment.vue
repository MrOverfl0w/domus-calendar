<template>
  <label>
    {{ label }}
    <select
      :value="modelValue"
      :disabled="disabled"
      @change="$emit('update:modelValue', $event.target.value)"
    >
      <option value="">Select recipe</option>
      <option v-for="recipe in recipes" :key="recipe.id" :value="recipe.id">
        {{ recipe.title }}
      </option>
    </select>
  </label>
</template>

<script setup>
defineProps({ label: String, recipes: Array, modelValue: String, disabled: Boolean });
defineEmits(["update:modelValue"]);
</script>
