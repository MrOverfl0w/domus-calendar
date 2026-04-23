<template>
  <Dashboard>
    <h3>Shopping List</h3>
    <form class="form-grid" @submit.prevent="addManualItem">
      <input v-model="manualItem" type="text" placeholder="Add manual item" :disabled="store.settings.parentalLock" />
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Add Manual</button>
    </form>

    <button class="btn" :disabled="store.settings.parentalLock" @click="autopopulate">
      Autopopulate Out of Stock
    </button>
    <div class="grid">
      <template v-for="(item, index) in store.shoppingLists" :key="item.id || index">
        <article v-if="editingListId === item.id" class="tile">
          <h4>Edit Shopping List {{ index + 1 }}</h4>
          <div class="shopping-edit-grid">
            <input
              v-model="editList.manualAddedCsv"
              type="text"
              placeholder="Manual items (comma separated)"
              :disabled="store.settings.parentalLock"
            />
            <div class="member-select-block">
              <div class="member-dropdown">
                <button
                  class="member-dropdown-toggle"
                  type="button"
                  :disabled="store.settings.parentalLock"
                  @click="productOpen = !productOpen"
                >
                  <span>{{ editList.productIds.length ? `${editList.productIds.length} products selected` : 'Select products' }}</span>
                  <span class="member-dropdown-caret">{{ productOpen ? '▲' : '▼' }}</span>
                </button>
                <div v-if="productOpen" class="member-dropdown-panel">
                  <input
                    v-model="productQuery"
                    class="member-dropdown-search"
                    type="text"
                    placeholder="Search products"
                    :disabled="store.settings.parentalLock"
                  />
                  <button
                    v-for="product in filteredProducts"
                    :key="product.id"
                    class="member-dropdown-option"
                    type="button"
                    :disabled="store.settings.parentalLock"
                    @click="toggleProductSelection(product.id)"
                  >
                    <span>{{ product.name }}</span>
                    <span class="member-dropdown-check" v-if="editList.productIds.includes(product.id)">Selected</span>
                  </button>
                  <p v-if="!filteredProducts.length" class="muted member-dropdown-empty">No products match your search.</p>
                </div>
              </div>
              <div class="member-pills" v-if="editList.productIds.length">
                <button
                  v-for="productId in editList.productIds"
                  :key="`product-${productId}`"
                  class="member-pill"
                  type="button"
                  :disabled="store.settings.parentalLock"
                  @click="removeProductSelection(productId)"
                >
                  {{ productName(productId) }} x
                </button>
              </div>
            </div>
          </div>
          <div class="inline-actions">
            <button class="btn" :disabled="store.settings.parentalLock" @click="saveList(item)">Save</button>
            <button class="btn btn-ghost" :disabled="store.settings.parentalLock" @click="cancelListEdit">Cancel</button>
          </div>
        </article>
        <ShoppingItem
          v-else
          :item="item"
          :index="index"
          :locked="store.settings.parentalLock"
          @edit="startListEdit"
          @remove="removeList"
        />
      </template>
    </div>
  </Dashboard>
</template>

<script setup>
import { computed, ref } from 'vue'
import Dashboard from "./Dashboard.vue";
import ShoppingItem from "./subcomponents/ShoppingItem.vue";
import { useDomusStore } from "../store";
import api from "../services/api";

const store = useDomusStore();
const manualItem = ref('')
const editingListId = ref('')
const productQuery = ref('')
const productOpen = ref(false)
const editList = ref({ manualAddedCsv: '', productIds: [] })

const filteredProducts = computed(() => {
  const query = productQuery.value.trim().toLowerCase()
  return store.products.filter((product) =>
    !query || product.name.toLowerCase().includes(query)
  )
})

const productName = (productId) =>
  store.products.find((product) => product.id === productId)?.name || productId

const parseCsv = (value) =>
  value
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)

const autopopulate = async () => {
  if (store.settings.parentalLock) {
    return
  }
  await api.post("/shopping-list/autopopulate");
  await store.refreshAll();
};

const addManualItem = async () => {
  if (store.settings.parentalLock || !manualItem.value.trim()) {
    return
  }

  const existing = store.shoppingLists[0]
  if (existing) {
    await api.put(`/shopping-list/${existing.id}`, {
      ...existing,
      manualAdded: [...(existing.manualAdded || []), manualItem.value.trim()]
    })
  } else {
    await api.post('/shopping-list', { productIds: [], manualAdded: [manualItem.value.trim()] })
  }

  manualItem.value = ''
  await store.refreshAll()
}

const removeList = async (list) => {
  if (store.settings.parentalLock) {
    return
  }

  if (editingListId.value === list.id) {
    editingListId.value = ''
  }

  await api.delete(`/shopping-list/${list.id}`)
  await store.refreshAll()
}

const startListEdit = (list) => {
  if (store.settings.parentalLock) {
    return
  }

  editingListId.value = list.id
  editList.value = {
    manualAddedCsv: (list.manualAdded || []).join(', '),
    productIds: [...(list.productIds || [])]
  }
  productQuery.value = ''
  productOpen.value = false
}

const cancelListEdit = () => {
  editingListId.value = ''
  productOpen.value = false
}

const toggleProductSelection = (productId) => {
  if (editList.value.productIds.includes(productId)) {
    editList.value.productIds = editList.value.productIds.filter((id) => id !== productId)
  } else {
    editList.value.productIds.push(productId)
  }
}

const removeProductSelection = (productId) => {
  editList.value.productIds = editList.value.productIds.filter((id) => id !== productId)
}

const saveList = async (list) => {
  if (store.settings.parentalLock) {
    return
  }

  const manualAdded = parseCsv(editList.value.manualAddedCsv)
  const productIds = [...editList.value.productIds]

  await api.put(`/shopping-list/${list.id}`, {
    ...list,
    manualAdded,
    productIds
  })

  editingListId.value = ''
  productOpen.value = false
  await store.refreshAll()
}
</script>
