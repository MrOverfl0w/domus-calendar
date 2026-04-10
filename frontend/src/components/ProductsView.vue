<template>
  <Dashboard>
    <h3>Products</h3>
    <form class="form-grid" @submit.prevent="createProduct">
      <input v-model="newProduct.name" type="text" placeholder="Product name" required :disabled="store.settings.parentalLock" />
      <input v-model.number="newProduct.quantity" type="number" min="0" placeholder="Quantity" :disabled="store.settings.parentalLock" />
      <input v-model="newProduct.expirationDate" type="date" :disabled="store.settings.parentalLock" />
      <label class="check-item">
        <input type="checkbox" v-model="newProduct.recurrentShopping" :disabled="store.settings.parentalLock" />
        <span>Recurrent shopping</span>
      </label>
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Add Product</button>
    </form>

    <div class="grid">
      <ProductCard
        v-for="product in store.products"
        :key="product.id"
        :product="product"
        :locked="store.settings.parentalLock"
        @decrease="decreaseQty"
        @toggle-stock="toggleStock"
        @add-shopping="addToShopping"
        @remove="removeProduct"
      />
    </div>
  </Dashboard>
</template>

<script setup>
import { ref } from 'vue'
import Dashboard from "./Dashboard.vue";
import ProductCard from "./subcomponents/ProductCard.vue";
import { useDomusStore } from "../store";
import api from '../services/api'

const store = useDomusStore();
const newProduct = ref({
  name: '',
  quantity: 1,
  expirationDate: '',
  recurrentShopping: false
})

const createProduct = async () => {
  if (store.settings.parentalLock) {
    return
  }

  await api.post('/products', {
    ...newProduct.value,
    inStock: Number(newProduct.value.quantity) > 0
  })

  newProduct.value = { name: '', quantity: 1, expirationDate: '', recurrentShopping: false }
  await store.refreshAll()
}

const decreaseQty = async (product) => {
  if (store.settings.parentalLock) {
    return
  }
  const quantity = Math.max((product.quantity || 0) - 1, 0)
  await api.put(`/products/${product.id}`, { ...product, quantity, inStock: quantity > 0 })
  await store.refreshAll()
}

const toggleStock = async (product) => {
  if (store.settings.parentalLock) {
    return
  }
  await api.put(`/products/${product.id}`, { ...product, inStock: !product.inStock })
  await store.refreshAll()
}

const addToShopping = async (product) => {
  if (store.settings.parentalLock) {
    return
  }

  const existing = store.shoppingLists[0]
  if (existing) {
    const productIds = Array.from(new Set([...(existing.productIds || []), product.id]))
    await api.put(`/shopping-list/${existing.id}`, { ...existing, productIds })
  } else {
    await api.post('/shopping-list', { productIds: [product.id], manualAdded: [] })
  }

  await store.refreshAll()
}

const removeProduct = async (product) => {
  if (store.settings.parentalLock) {
    return
  }
  await api.delete(`/products/${product.id}`)
  await store.refreshAll()
}
</script>
