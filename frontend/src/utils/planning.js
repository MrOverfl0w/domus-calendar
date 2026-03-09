export function toSlot(value) {
  return value ? [value] : []
}

export function groupTasksByTimeOfDay(tasks) {
  return {
    morning: tasks.filter((task) => task.timeOfDay === 'morning'),
    afternoon: tasks.filter((task) => task.timeOfDay === 'afternoon'),
    evening: tasks.filter((task) => task.timeOfDay === 'evening')
  }
}
