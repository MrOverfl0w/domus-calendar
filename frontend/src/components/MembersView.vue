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
        <template v-if="editingMemberId === member.id">
          <div class="member-edit-grid">
            <input v-model="editMember.name" type="text" placeholder="Member name" required :disabled="store.settings.parentalLock" />
            <input v-model="editMember.birthday" type="date" required :disabled="store.settings.parentalLock" />
            <input v-model="editMember.color" type="color" :disabled="store.settings.parentalLock" />
          </div>
        </template>
        <template v-else>
          <h4>{{ member.name }}</h4>
          <p>Birthday: {{ member.birthday }}</p>
        </template>

        <div class="inline-actions">
          <template v-if="editingMemberId === member.id">
            <button class="btn" :disabled="store.settings.parentalLock" @click="saveMember(member)">Save</button>
            <button class="btn btn-ghost" :disabled="store.settings.parentalLock" @click="cancelEdit">Cancel</button>
          </template>
          <template v-else>
            <button class="btn" :disabled="store.settings.parentalLock" @click="startEdit(member)">Edit</button>
          </template>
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
const editingMemberId = ref('')
const editMember = ref({ name: '', birthday: '', color: '#2C3E50' })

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
  if (editingMemberId.value === member.id) {
    editingMemberId.value = ''
  }
  await store.refreshAll()
}

const startEdit = (member) => {
  if (store.settings.parentalLock) {
    return
  }

  editingMemberId.value = member.id
  editMember.value = {
    name: member.name || '',
    birthday: member.birthday || '',
    color: member.color || '#2C3E50'
  }
}

const cancelEdit = () => {
  editingMemberId.value = ''
}

const saveMember = async (member) => {
  if (store.settings.parentalLock) {
    return
  }

  if (!editMember.value.name || !editMember.value.birthday) {
    return
  }

  await api.put(`/members/${member.id}`, {
    ...member,
    ...editMember.value
  })

  editingMemberId.value = ''
  await store.refreshAll()
}
</script>
