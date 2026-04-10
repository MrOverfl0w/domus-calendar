<template>
  <Dashboard>
    <h3>Recipes</h3>
    <form class="form-grid" @submit.prevent="createRecipe">
      <input v-model="newRecipe.title" type="text" placeholder="Recipe title" required :disabled="store.settings.parentalLock" />
      <textarea v-model="newRecipe.instructions" placeholder="Instructions" :disabled="store.settings.parentalLock" />
      <div class="inline-actions">
        <select v-model="ingredientDraft.productId" :disabled="store.settings.parentalLock">
          <option value="">Ingredient product</option>
          <option v-for="product in store.products" :key="product.id" :value="product.id">{{ product.name }}</option>
        </select>
        <input v-model.number="ingredientDraft.requiredQty" type="number" min="1" :disabled="store.settings.parentalLock" />
        <button class="btn btn-ghost" type="button" :disabled="store.settings.parentalLock" @click="addIngredient">Add Ingredient</button>
      </div>
      <p class="muted">{{ ingredientSummary }}</p>
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Create Recipe</button>
    </form>

    <div class="grid">
      <div v-for="recipe in store.recipes" :key="recipe.id">
        <RecipeCard
          :recipe="recipe"
          :missing-count="recipeStatus(recipe).missing"
          :insufficient-count="recipeStatus(recipe).insufficient"
        />
        <button class="btn" :disabled="store.settings.parentalLock" @click="openPrepare(recipe)">
          Prepared
        </button>
        <button class="btn btn-ghost" :disabled="store.settings.parentalLock" @click="removeRecipe(recipe)">Delete</button>
      </div>
    </div>
    <RecipePreparePopup
      :open="showPrepare"
      :recipe="selectedRecipe"
      :locked="store.settings.parentalLock"
      :products="store.products"
      @close="showPrepare = false"
      @confirm="prepareRecipe"
    />
  </Dashboard>
</template>

<script setup>
import { computed, ref } from "vue";
import Dashboard from "./Dashboard.vue";
import RecipeCard from "./subcomponents/RecipeCard.vue";
import RecipePreparePopup from "./subcomponents/RecipePreparePopup.vue";
import { useDomusStore } from "../store";
import api from "../services/api";

const store = useDomusStore();
const showPrepare = ref(false);
const selectedRecipe = ref(null);
const newRecipe = ref({ title: '', instructions: '', ingredients: [] })
const ingredientDraft = ref({ productId: '', requiredQty: 1 })

const ingredientSummary = computed(() =>
  (newRecipe.value.ingredients || [])
    .map((item) => {
      const product = store.products.find((p) => p.id === item.productId)
      return `${product?.name || item.productId} x${item.requiredQty}`
    })
    .join(', ') || 'No ingredients added'
)

const addIngredient = () => {
  if (!ingredientDraft.value.productId || ingredientDraft.value.requiredQty < 1) {
    return
  }
  newRecipe.value.ingredients.push({ ...ingredientDraft.value })
  ingredientDraft.value = { productId: '', requiredQty: 1 }
}

const createRecipe = async () => {
  if (store.settings.parentalLock || !newRecipe.value.title) {
    return
  }

  await api.post('/recipes', {
    title: newRecipe.value.title,
    instructions: newRecipe.value.instructions,
    ingredients: newRecipe.value.ingredients
  })

  newRecipe.value = { title: '', instructions: '', ingredients: [] }
  await store.refreshAll()
}

const recipeStatus = (recipe) => {
  let missing = 0
  let insufficient = 0

  for (const ingredient of recipe.ingredients || []) {
    const product = store.products.find((item) => item.id === ingredient.productId)
    if (!product) {
      missing += 1
      continue
    }
    if ((product.quantity || 0) < ingredient.requiredQty) {
      insufficient += 1
    }
  }

  return { missing, insufficient }
}

const openPrepare = (recipe) => {
  if (store.settings.parentalLock) {
    return
  }
  selectedRecipe.value = recipe;
  showPrepare.value = true;
};

const prepareRecipe = async (adjustments) => {
  if (!selectedRecipe.value) return;

  await api.post(`/recipes/${selectedRecipe.value.id}/prepare`, {
    adjustments,
  });
  showPrepare.value = false;
  await store.refreshAll();
};

const removeRecipe = async (recipe) => {
  if (store.settings.parentalLock) {
    return
  }
  await api.delete(`/recipes/${recipe.id}`)
  await store.refreshAll()
}
</script>
