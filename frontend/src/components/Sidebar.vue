<template>
  <aside class="sidebar">
    <h2 class="logo">Domus</h2>
    <section class="status-panel">
      <p><strong>Stars:</strong> {{ store.rewards.stars }}</p>
      <p><strong>Lock:</strong> {{ store.settings.parentalLock ? 'On' : 'Off' }}</p>
      <p><strong>Sleep:</strong> {{ store.settings.sleepStart }} - {{ store.settings.sleepEnd }}</p>
    </section>
    <nav>
      <RouterLink to="/members">Members</RouterLink>
      <RouterLink to="/calendar">Calendar</RouterLink>
      <RouterLink to="/tasks">Tasks</RouterLink>
      <RouterLink to="/lists">Lists</RouterLink>
      <RouterLink to="/products">Products</RouterLink>
      <RouterLink to="/shopping-list">Shopping List</RouterLink>
      <RouterLink to="/recipes">Recipes</RouterLink>
      <RouterLink to="/meal-planning">Meal Planning</RouterLink>
    </nav>
  </aside>
</template>

<script setup>
import { useDomusStore } from '../store'

const store = useDomusStore()
</script>
