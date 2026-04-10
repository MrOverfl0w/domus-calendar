<template>
  <article class="tile">
    <h4>{{ plan.date }}</h4>
    <MealSlot title="Breakfast" :recipes="plan.breakfast" :recipeMap="recipeMap" />
    <MealSlot title="Lunch" :recipes="plan.lunch" :recipeMap="recipeMap" />
    <MealSlot title="Dinner" :recipes="plan.dinner" :recipeMap="recipeMap" />
    <MealSlot title="Snack" :recipes="plan.snack" :recipeMap="recipeMap" />
    <button class="btn" :disabled="locked" @click="$emit('edit', plan)">Edit Plan</button>
    <button class="btn btn-ghost" :disabled="locked" @click="$emit('remove', plan)">Delete Plan</button>
  </article>
</template>

<script setup>
import MealSlot from "./MealSlot.vue";
defineProps({ plan: Object, recipeMap: Object, locked: Boolean });
defineEmits(['edit', 'remove']);
</script>
