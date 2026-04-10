<template>
  <Dashboard>
    <h3>Lists</h3>
    <form class="form-grid" @submit.prevent="createList">
      <input v-model="newList.title" type="text" placeholder="List title" required :disabled="store.settings.parentalLock" />
      <input v-model="newList.tasksCsv" type="text" placeholder="Tasks (comma separated)" :disabled="store.settings.parentalLock" />
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Create List</button>
    </form>

    <div class="grid">
      <article class="tile" v-for="list in store.lists" :key="list.id">
        <h4>{{ list.title }}</h4>
        <ChecklistItem
          v-for="(task, index) in list.tasks"
          :key="`${task.title}-${index}`"
          :item="task"
          :locked="store.settings.parentalLock"
          @toggle="toggleTask(list, index)"
        />
        <button class="btn btn-ghost" :disabled="store.settings.parentalLock" @click="removeList(list)">Delete List</button>
      </article>
    </div>
  </Dashboard>
</template>

<script setup>
import { ref } from 'vue'
import Dashboard from "./Dashboard.vue";
import ChecklistItem from "./subcomponents/ChecklistItem.vue";
import { useDomusStore } from "../store";
import api from '../services/api'

const store = useDomusStore();
const newList = ref({ title: '', tasksCsv: '' })

const createList = async () => {
  if (store.settings.parentalLock) {
    return
  }

  const tasks = newList.value.tasksCsv
    .split(',')
    .map((item) => item.trim())
    .filter(Boolean)
    .map((title) => ({ title, done: false }))

  await api.post('/lists', {
    title: newList.value.title,
    assignedMembers: [],
    tasks
  })

  newList.value = { title: '', tasksCsv: '' }
  await store.refreshAll()
}

const toggleTask = async (list, index) => {
  if (store.settings.parentalLock) {
    return
  }

  const tasks = [...(list.tasks || [])]
  tasks[index] = { ...tasks[index], done: !tasks[index].done }
  await api.put(`/lists/${list.id}`, { ...list, tasks })
  await store.refreshAll()
}

const removeList = async (list) => {
  if (store.settings.parentalLock) {
    return
  }
  await api.delete(`/lists/${list.id}`)
  await store.refreshAll()
}
</script>
