<template>
  <Dashboard>
    <h3>Lists</h3>
    <div class="grid">
      <article class="tile" v-for="list in store.lists" :key="list.id">
        <h4>{{ list.title }}</h4>
        <ChecklistItem
          v-for="task in list.tasks"
          :key="task.title"
          :item="task"
        />
      </article>
    </div>
  </Dashboard>
</template>

<script setup>
import Dashboard from "./Dashboard.vue";
import ChecklistItem from "./subcomponents/ChecklistItem.vue";
import { useDomusStore } from "../store";

const store = useDomusStore();
</script>
