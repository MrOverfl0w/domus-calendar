<template>
  <article class="tile">
    <h4>{{ plan.date }}</h4>
    <MealSlot title="Breakfast" :recipes="plan.breakfast" />
    <MealSlot title="Lunch" :recipes="plan.lunch" />
    <MealSlot title="Dinner" :recipes="plan.dinner" />
    <MealSlot title="Snack" :recipes="plan.snack" />
  </article>
</template>

<script setup>
import MealSlot from "./MealSlot.vue";
defineProps({ plan: Object });
</script>
