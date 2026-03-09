<template>
  <Dashboard>
    <h3>Shopping List</h3>
    <button class="btn" :disabled="store.settings.parentalLock" @click="autopopulate">
      Autopopulate Out of Stock
    </button>
    <div class="grid">
      <ShoppingItem
        v-for="(item, index) in store.shoppingLists"
        :key="item.id || index"
        :item="item"
        :index="index"
      />
    </div>
  </Dashboard>
</template>

<script setup>
import Dashboard from "./Dashboard.vue";
import ShoppingItem from "./subcomponents/ShoppingItem.vue";
import { useDomusStore } from "../store";
import api from "../services/api";

const store = useDomusStore();

const autopopulate = async () => {
  if (store.settings.parentalLock) {
    return
  }
  await api.post("/shopping-list/autopopulate");
  await store.refreshAll();
};
</script>
