<template>
  <Dashboard>
    <h3>Meal Planning</h3>
    <form class="meal-form" @submit.prevent="savePlan">
      <input v-model="date" type="date" required :disabled="store.settings.parentalLock" />
      <RecipeAssignment
        label="Breakfast"
        :recipes="store.recipes"
        v-model="breakfast"
        :disabled="store.settings.parentalLock"
      />
      <RecipeAssignment
        label="Lunch"
        :recipes="store.recipes"
        v-model="lunch"
        :disabled="store.settings.parentalLock"
      />
      <RecipeAssignment
        label="Dinner"
        :recipes="store.recipes"
        v-model="dinner"
        :disabled="store.settings.parentalLock"
      />
      <RecipeAssignment
        label="Snack"
        :recipes="store.recipes"
        v-model="snack"
        :disabled="store.settings.parentalLock"
      />
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Save Day Plan</button>
    </form>

    <div class="grid">
      <DayPlan v-for="plan in store.mealPlans" :key="plan.id" :plan="plan" />
    </div>
  </Dashboard>
</template>

<script setup>
import { ref } from "vue";
import Dashboard from "./Dashboard.vue";
import DayPlan from "./subcomponents/DayPlan.vue";
import RecipeAssignment from "./subcomponents/RecipeAssignment.vue";
import { useDomusStore } from "../store";
import api from "../services/api";
import { toSlot } from "../utils/planning";

const store = useDomusStore();
const date = ref("");
const breakfast = ref("");
const lunch = ref("");
const dinner = ref("");
const snack = ref("");

const savePlan = async () => {
  if (store.settings.parentalLock) {
    return
  }
  await api.post("/meal-plans", {
    date: date.value,
    breakfast: toSlot(breakfast.value),
    lunch: toSlot(lunch.value),
    dinner: toSlot(dinner.value),
    snack: toSlot(snack.value),
  });

  date.value = "";
  breakfast.value = "";
  lunch.value = "";
  dinner.value = "";
  snack.value = "";

  await store.refreshAll();
};
</script>
