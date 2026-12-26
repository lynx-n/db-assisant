<template>
  <span class="db-type-icon" :class="`db-type-${normalizedType}`">
    <div class="icon-wrapper">
      <img v-if="normalizedType === 'mysql'" src="../assets/mysql-icon.svg" :alt="type" />
      <img v-else-if="normalizedType === 'postgresql'" src="../assets/postgresql-icon.svg" :alt="type" />
      <img v-else-if="normalizedType === 'redis'" src="../assets/redis-icon.svg" :alt="type" />
      <img v-else-if="normalizedType === 'mongodb'" src="../assets/mongodb-icon.svg" :alt="type" />
      <img v-else src="../assets/db-icons.svg" :alt="type" />
    </div>
    <span v-if="showText" class="db-type-text">{{ type }}</span>
  </span>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  type: {
    type: String,
    required: true
  },
  showText: {
    type: Boolean,
    default: false
  },
  size: {
    type: String,
    default: 'default', // 'small', 'default', 'large'
    validator: (value) => ['small', 'default', 'large'].includes(value)
  }
})

const normalizedType = computed(() => {
  if (!props.type) return 'unknown'
  return props.type.toLowerCase()
})
</script>

<style scoped>
.db-type-icon {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.icon-wrapper {
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  overflow: hidden;
  background-color: rgba(0, 0, 0, 0.03);
  transition: all 0.3s;
}

.db-type-icon.db-type-mysql .icon-wrapper {
  background-color: rgba(68, 121, 161, 0.1);
}

.db-type-icon.db-type-postgresql .icon-wrapper {
  background-color: rgba(51, 103, 145, 0.1);
}

.db-type-icon.db-type-redis .icon-wrapper {
  background-color: rgba(220, 56, 45, 0.1);
}

.db-type-icon.db-type-mongodb .icon-wrapper {
  background-color: rgba(77, 179, 61, 0.1);
}

.db-type-icon img {
  width: 20px;
  height: 20px;
  padding: 4px;
  transition: all 0.3s;
}

.db-type-icon:hover img {
  transform: scale(1.1);
}

.db-type-icon:hover .icon-wrapper {
  box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.1);
}

.db-type-text {
  font-size: 14px;
  font-weight: 500;
  color: rgba(0, 0, 0, 0.85);
}

/* 尺寸变体 */
.db-type-icon[size="small"] .icon-wrapper {
  width: 24px;
  height: 24px;
}

.db-type-icon[size="small"] img {
  width: 16px;
  height: 16px;
  padding: 4px;
}

.db-type-icon[size="default"] .icon-wrapper {
  width: 32px;
  height: 32px;
}

.db-type-icon[size="large"] .icon-wrapper {
  width: 40px;
  height: 40px;
}

.db-type-icon[size="large"] img {
  width: 24px;
  height: 24px;
  padding: 8px;
}
</style>
