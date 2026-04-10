import { createRouter, createWebHistory } from 'vue-router'
import CalendarView from '../components/CalendarView.vue'
import MembersView from '../components/MembersView.vue'
import TasksView from '../components/TasksView.vue'
import ListsView from '../components/ListsView.vue'
import ProductsView from '../components/ProductsView.vue'
import ShoppingListView from '../components/ShoppingListView.vue'
import RecipesView from '../components/RecipesView.vue'
import MealPlanningView from '../components/MealPlanningView.vue'

const routes = [
  { path: '/', redirect: '/calendar' },
  { path: '/members', component: MembersView },
  { path: '/calendar', component: CalendarView },
  { path: '/tasks', component: TasksView },
  { path: '/lists', component: ListsView },
  { path: '/products', component: ProductsView },
  { path: '/shopping-list', component: ShoppingListView },
  { path: '/recipes', component: RecipesView },
  { path: '/meal-planning', component: MealPlanningView }
]

export default createRouter({
  history: createWebHistory(),
  routes
})
