<template>
  <Dashboard>
    <h3>Recipes</h3>
    <div class="grid">
      <div v-for="recipe in store.recipes" :key="recipe.id">
        <RecipeCard :recipe="recipe" />
        <button class="btn" :disabled="store.settings.parentalLock" @click="openPrepare(recipe)">
          Prepared
        </button>
      </div>
    </div>
    <RecipePreparePopup
      :open="showPrepare"
      :recipe="selectedRecipe"
      :locked="store.settings.parentalLock"
      @close="showPrepare = false"
      @confirm="prepareRecipe"
    />
  </Dashboard>
</template>

<script setup>
import { ref } from "vue";
import Dashboard from "./Dashboard.vue";
import RecipeCard from "./subcomponents/RecipeCard.vue";
import RecipePreparePopup from "./subcomponents/RecipePreparePopup.vue";
import { useDomusStore } from "../store";
import api from "../services/api";

const store = useDomusStore();
const showPrepare = ref(false);
const selectedRecipe = ref(null);

const openPrepare = (recipe) => {
  if (store.settings.parentalLock) {
    return
  }
  selectedRecipe.value = recipe;
  showPrepare.value = true;
};

const prepareRecipe = async () => {
  if (!selectedRecipe.value) return;

  const adjustments = (selectedRecipe.value.ingredients || []).map(
    (ingredient) => ({
      productId: ingredient.productId,
      reduceBy: ingredient.requiredQty,
      applyReduction: true,
      markOutOfStock: false,
    }),
  );

  await api.post(`/recipes/${selectedRecipe.value.id}/prepare`, {
    adjustments,
  });
  showPrepare.value = false;
  await store.refreshAll();
};
</script>
