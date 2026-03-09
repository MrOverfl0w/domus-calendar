<template>
  <Dashboard>
    <div class="view-header">
      <h3>Tasks</h3>
      <p class="reward-chip">Stars Earned: {{ store.rewards.stars }}</p>
    </div>
    <section v-for="period in periods" :key="period">
      <h4>{{ period }}</h4>
      <div class="grid">
        <TaskCard
          v-for="task in filtered(period)"
          :key="task.id"
          :task="task"
          :locked="store.settings.parentalLock"
          @complete="completeTask"
        />
      </div>
    </section>
  </Dashboard>
</template>

<script setup>
import Dashboard from "./Dashboard.vue";
import TaskCard from "./subcomponents/TaskCard.vue";
import { useDomusStore } from "../store";
import { groupTasksByTimeOfDay } from "../utils/planning";
import api from '../services/api'

const store = useDomusStore();
const periods = ["morning", "afternoon", "evening"];
const filtered = (period) => groupTasksByTimeOfDay(store.tasks)[period];

const completeTask = async (task) => {
  if (store.settings.parentalLock || task.completed) {
    return
  }

  await api.put(`/tasks/${task.id}`, { ...task, completed: true })
  store.addStar(1)
  await store.refreshAll()
}
</script>
