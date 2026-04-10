<template>
  <div class="popup" v-if="open">
    <h4>Prepare {{ recipe?.title }}</h4>
    <div class="grid" v-if="adjustments.length">
      <article class="tile" v-for="adj in adjustments" :key="adj.productId">
        <p><strong>{{ productName(adj.productId) }}</strong></p>
        <label class="check-item">
          <input type="checkbox" v-model="adj.applyReduction" :disabled="locked" />
          <span>Apply reduction</span>
        </label>
        <label class="check-item">
          <input type="checkbox" v-model="adj.markOutOfStock" :disabled="locked" />
          <span>Mark out of stock</span>
        </label>
        <label>
          Reduce by
          <input type="number" min="0" v-model.number="adj.reduceBy" :disabled="locked" />
        </label>
      </article>
    </div>

    <div class="inline-actions">
      <button class="btn" :disabled="locked" @click="confirm">Confirm</button>
      <button class="btn btn-ghost" @click="$emit('close')">Cancel</button>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({ open: Boolean, recipe: Object, locked: Boolean, products: Array });
const emit = defineEmits(["confirm", "close"]);

const adjustments = ref([])

watch(
  () => [props.open, props.recipe],
  () => {
    if (!props.open || !props.recipe) {
      adjustments.value = []
      return
    }

    adjustments.value = (props.recipe.ingredients || []).map((ingredient) => {
      const product = (props.products || []).find((item) => item.id === ingredient.productId)
      const insufficient = !product || product.quantity < ingredient.requiredQty
      return {
        productId: ingredient.productId,
        reduceBy: ingredient.requiredQty,
        applyReduction: !insufficient,
        markOutOfStock: insufficient
      }
    })
  },
  { immediate: true }
)

const productName = (productId) => {
  const product = (props.products || []).find((item) => item.id === productId)
  return product?.name || `Product ${productId}`
}

const confirm = () => {
  emit('confirm', adjustments.value)
}
</script>
