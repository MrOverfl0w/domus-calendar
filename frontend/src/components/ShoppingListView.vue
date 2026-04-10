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
      <ShoppingItem
        v-for="(item, index) in store.shoppingLists"
        :key="item.id || index"
        :item="item"
        :index="index"
        :locked="store.settings.parentalLock"
        @remove="removeList"
      />
    </div>
  </Dashboard>
</template>

<script setup>
import { ref } from 'vue'
import Dashboard from "./Dashboard.vue";
import ShoppingItem from "./subcomponents/ShoppingItem.vue";
import { useDomusStore } from "../store";
import api from "../services/api";

const store = useDomusStore();
const manualItem = ref('')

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
  await api.delete(`/shopping-list/${list.id}`)
  await store.refreshAll()
}
</script>
