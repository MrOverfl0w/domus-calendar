<template>
  <Dashboard>
    <h3>Members</h3>
    <form class="form-grid" @submit.prevent="createMember">
      <input v-model="newMember.name" type="text" placeholder="Member name" required :disabled="store.settings.parentalLock" />
      <input v-model="newMember.birthday" type="date" required :disabled="store.settings.parentalLock" />
      <input v-model="newMember.color" type="color" :disabled="store.settings.parentalLock" />
      <button class="btn" type="submit" :disabled="store.settings.parentalLock">Add Member</button>
    </form>

    <div class="grid">
      <article class="tile" v-for="member in store.members" :key="member.id" :style="{ borderLeftColor: member.color || '#2C3E50' }">
        <h4>{{ member.name }}</h4>
        <p>Birthday: {{ member.birthday }}</p>
        <div class="inline-actions">
          <button class="btn btn-ghost" :disabled="store.settings.parentalLock" @click="removeMember(member)">Delete</button>
        </div>
      </article>
    </div>
  </Dashboard>
</template>

<script setup>
import { ref } from 'vue'
import Dashboard from './Dashboard.vue'
import { useDomusStore } from '../store'
import api from '../services/api'

const store = useDomusStore()
const newMember = ref({ name: '', birthday: '', color: '#2C3E50' })

const createMember = async () => {
  if (store.settings.parentalLock) {
    return
  }

  await api.post('/members', { ...newMember.value })
  newMember.value = { name: '', birthday: '', color: '#2C3E50' }
  await store.refreshAll()
}

const removeMember = async (member) => {
  if (store.settings.parentalLock) {
    return
  }

  await api.delete(`/members/${member.id}`)
  await store.refreshAll()
}
</script>
