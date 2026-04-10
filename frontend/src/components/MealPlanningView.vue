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
      <article class="tile" v-for="week in weekSummary" :key="week.label">
        <h4>{{ week.label }}</h4>
        <p>{{ week.count }} planned day(s)</p>
      </article>
    </div>

    <div class="grid">
      <template v-for="plan in store.mealPlans" :key="plan.id">
        <article v-if="editingPlanId === plan.id" class="tile">
          <h4>Edit Day Plan</h4>
          <div class="meal-edit-grid">
            <input v-model="editPlan.date" type="date" required :disabled="store.settings.parentalLock" />
            <RecipeAssignment
              label="Breakfast"
              :recipes="store.recipes"
              v-model="editPlan.breakfast"
              :disabled="store.settings.parentalLock"
            />
            <RecipeAssignment
              label="Lunch"
              :recipes="store.recipes"
              v-model="editPlan.lunch"
              :disabled="store.settings.parentalLock"
            />
            <RecipeAssignment
              label="Dinner"
              :recipes="store.recipes"
              v-model="editPlan.dinner"
              :disabled="store.settings.parentalLock"
            />
            <RecipeAssignment
              label="Snack"
              :recipes="store.recipes"
              v-model="editPlan.snack"
              :disabled="store.settings.parentalLock"
            />
          </div>
          <div class="inline-actions">
            <button class="btn" :disabled="store.settings.parentalLock" @click="savePlanEdit(plan)">Save</button>
            <button class="btn btn-ghost" :disabled="store.settings.parentalLock" @click="cancelPlanEdit">Cancel</button>
          </div>
        </article>
        <DayPlan
          v-else
          :plan="plan"
          :recipe-map="recipeMap"
          :locked="store.settings.parentalLock"
          @edit="startPlanEdit"
          @remove="removePlan"
        />
      </template>
    </div>
  </Dashboard>
</template>

<script setup>
import { computed, ref } from "vue";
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
const editingPlanId = ref('')
const editPlan = ref({
  date: '',
  breakfast: '',
  lunch: '',
  dinner: '',
  snack: ''
})

const recipeMap = computed(() =>
  Object.fromEntries(store.recipes.map((recipe) => [recipe.id, recipe.title]))
)

const weekSummary = computed(() => {
  const groups = new Map()
  for (const plan of store.mealPlans) {
    const date = new Date(plan.date)
    const weekStart = new Date(date)
    weekStart.setDate(date.getDate() - date.getDay())
    const label = `Week of ${weekStart.toLocaleDateString()}`
    groups.set(label, (groups.get(label) || 0) + 1)
  }
  return [...groups.entries()].map(([label, count]) => ({ label, count }))
})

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

const removePlan = async (plan) => {
  if (store.settings.parentalLock) {
    return
  }

  if (editingPlanId.value === plan.id) {
    editingPlanId.value = ''
  }

  await api.delete(`/meal-plans/${plan.id}`)
  await store.refreshAll()
}

const startPlanEdit = (plan) => {
  if (store.settings.parentalLock) {
    return
  }

  editingPlanId.value = plan.id
  editPlan.value = {
    date: plan.date ? plan.date.slice(0, 10) : '',
    breakfast: plan.breakfast?.[0] || '',
    lunch: plan.lunch?.[0] || '',
    dinner: plan.dinner?.[0] || '',
    snack: plan.snack?.[0] || ''
  }
}

const cancelPlanEdit = () => {
  editingPlanId.value = ''
}

const savePlanEdit = async (plan) => {
  if (store.settings.parentalLock || !editPlan.value.date) {
    return
  }

  await api.put(`/meal-plans/${plan.id}`, {
    ...plan,
    date: editPlan.value.date,
    breakfast: toSlot(editPlan.value.breakfast),
    lunch: toSlot(editPlan.value.lunch),
    dinner: toSlot(editPlan.value.dinner),
    snack: toSlot(editPlan.value.snack)
  })

  editingPlanId.value = ''
  await store.refreshAll()
}
</script>
