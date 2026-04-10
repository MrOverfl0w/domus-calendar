<template>
  <Dashboard>
    <form class="form-grid" @submit.prevent="createTask">
      <input v-model="newTask.title" type="text" placeholder="Task title" required :disabled="store.settings.parentalLock" />
      <select v-model="newTask.timeOfDay" :disabled="store.settings.parentalLock">
        <option value="morning">Morning</option>
        <option value="afternoon">Afternoon</option>
        <option value="evening">Evening</option>
      </select>
      <input v-model="newTask.dueTime" type="time" :disabled="store.settings.parentalLock" />
      <input v-model="newTask.recurrence" type="text" placeholder="daily / weekly / once" :disabled="store.settings.parentalLock" />
      <select v-model="newTask.assignedMemberId" :disabled="store.settings.parentalLock">
        <option value="">Unassigned</option>
        <option v-for="member in store.members" :key="member.id" :value="member.id">{{ member.name }}</option>
      </select>
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Add Task</button>
    </form>

    <div class="view-header">
      <h3>Tasks</h3>
      <p class="reward-chip">Stars Earned: {{ store.rewards.stars }}</p>
    </div>
    <section v-for="period in periods" :key="period">
      <h4>{{ period }}</h4>
      <div class="grid">
        <template v-for="task in filtered(period)" :key="task.id">
          <article v-if="editingTaskId === task.id" class="tile">
            <div class="task-edit-grid">
              <input v-model="editTask.title" type="text" placeholder="Task title" required :disabled="store.settings.parentalLock" />
              <select v-model="editTask.timeOfDay" :disabled="store.settings.parentalLock">
                <option value="morning">Morning</option>
                <option value="afternoon">Afternoon</option>
                <option value="evening">Evening</option>
              </select>
              <input v-model="editTask.dueTime" type="time" :disabled="store.settings.parentalLock" />
              <input v-model="editTask.recurrence" type="text" placeholder="daily / weekly / once" :disabled="store.settings.parentalLock" />
              <select v-model="editTask.assignedMemberId" :disabled="store.settings.parentalLock">
                <option value="">Unassigned</option>
                <option v-for="member in store.members" :key="member.id" :value="member.id">{{ member.name }}</option>
              </select>
            </div>
            <div class="inline-actions">
              <button class="btn" :disabled="store.settings.parentalLock" @click="saveTask(task)">Save</button>
              <button class="btn btn-ghost" :disabled="store.settings.parentalLock" @click="cancelTaskEdit">Cancel</button>
            </div>
          </article>
          <TaskCard
            v-else
            :task="task"
            :locked="store.settings.parentalLock"
            @complete="completeTask"
            @edit="startTaskEdit"
            @remove="removeTask"
          />
        </template>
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
import { ref } from 'vue'

const store = useDomusStore();
const periods = ["morning", "afternoon", "evening"];
const filtered = (period) => groupTasksByTimeOfDay(store.tasks)[period];
const newTask = ref({
  title: '',
  timeOfDay: 'morning',
  dueTime: '',
  recurrence: 'daily',
  assignedMemberId: ''
})
const editingTaskId = ref('')
const editTask = ref({
  title: '',
  timeOfDay: 'morning',
  dueTime: '',
  recurrence: 'daily',
  assignedMemberId: ''
})

const createTask = async () => {
  if (store.settings.parentalLock) {
    return
  }

  await api.post('/tasks', {
    ...newTask.value,
    image: '',
    completed: false
  })

  newTask.value = { title: '', timeOfDay: 'morning', dueTime: '', recurrence: 'daily', assignedMemberId: '' }
  await store.refreshAll()
}

const completeTask = async (task) => {
  if (store.settings.parentalLock || task.completed) {
    return
  }

  await api.put(`/tasks/${task.id}`, { ...task, completed: true })
  store.addStar(1)
  await store.refreshAll()
}

const removeTask = async (task) => {
  if (store.settings.parentalLock) {
    return
  }

  if (editingTaskId.value === task.id) {
    editingTaskId.value = ''
  }

  await api.delete(`/tasks/${task.id}`)
  await store.refreshAll()
}

const startTaskEdit = (task) => {
  if (store.settings.parentalLock) {
    return
  }

  editingTaskId.value = task.id
  editTask.value = {
    title: task.title || '',
    timeOfDay: task.timeOfDay || 'morning',
    dueTime: task.dueTime || '',
    recurrence: task.recurrence || 'daily',
    assignedMemberId: task.assignedMemberId || ''
  }
}

const cancelTaskEdit = () => {
  editingTaskId.value = ''
}

const saveTask = async (task) => {
  if (store.settings.parentalLock) {
    return
  }

  if (!editTask.value.title) {
    return
  }

  await api.put(`/tasks/${task.id}`, {
    ...task,
    ...editTask.value
  })

  editingTaskId.value = ''
  await store.refreshAll()
}
</script>
