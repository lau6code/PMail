<template>
  <div class="sidebar-main">
    <div class="brand">
      <router-link to="/" class="brand-link">
        <span class="brand-dot"></span>
        <span class="brand-text">PMail</span>
      </router-link>
    </div>
    <div class="search-box">
      <el-input
        v-model="searchQuery"
        :placeholder="lang.search"
        prefix-icon="Search"
        clearable
        class="custom-search"
      />
    </div>

    <div class="menu-container">
      <el-menu
        :default-active="activeGroup"
        class="sidebar-menu"
        @select="handleMenuSelect"
      >
        <el-menu-item v-for="item in data" :key="item.tag" :index="item.tag">
          <span class="menu-label">{{ item.label }}</span>
        </el-menu-item>

        <el-sub-menu index="settings">
          <template #title>
            <span class="menu-label">{{ lang.settings }}</span>
          </template>
          <el-menu-item index="settings.security">
            <span class="menu-label">{{ lang.security }}</span>
          </el-menu-item>
          <el-menu-item index="settings.group">
            <span class="menu-label">{{ lang.group_settings }}</span>
          </el-menu-item>
          <el-menu-item index="settings.rule">
            <span class="menu-label">{{ lang.rule_setting }}</span>
          </el-menu-item>
          <el-menu-item v-if="isAdmin" index="settings.user">
            <span class="menu-label">{{ lang.user_management }}</span>
          </el-menu-item>
          <el-menu-item index="settings.plugin">
            <span class="menu-label">{{ lang.plugin_settings }}</span>
          </el-menu-item>
        </el-sub-menu>
      </el-menu>
    </div>
    <div class="sidebar-footer" v-if="isLogin">
      <button class="logout-btn" @click="logout">
        <el-icon><SwitchButton /></el-icon>
        <span>{{ lang.logout }}</span>
      </button>
    </div>
  </div>
</template>

<script setup>
import { useRouter, useRoute } from "vue-router";
import { ref, watch, computed } from "vue";
import useGroupStore from "../stores/group";
import lang from "../i18n/i18n";
import { http } from "@/utils/axios";
import { useGlobalStatusStore } from "../stores/useGlobalStatusStore";
import { SwitchButton } from "@element-plus/icons-vue";

const groupStore = useGroupStore();
const globalStatus = useGlobalStatusStore();
const isAdmin = computed(() => !!globalStatus.userInfos.is_admin);
const isLogin = computed(() => globalStatus.isLogin);
const router = useRouter();
const route = useRoute();
const data = ref([]);
const searchQuery = ref("");
const activeGroup = ref("");

// Initialize active menu from current route (so navigating directly to /settings/* highlights it)
const syncActiveFromRoute = () => {
  if (route.path.startsWith("/settings/")) {
    activeGroup.value = "settings." + route.path.split("/")[2];
  } else {
    activeGroup.value = groupStore.tag;
  }
};
syncActiveFromRoute();

// Keep active menu synced with route changes (back/forward, deep links)
watch(() => route.path, syncActiveFromRoute);

// Keep active menu synced with group store changes
watch(() => groupStore.tag, (newVal) => {
  if (!route.path.startsWith("/settings/")) {
    activeGroup.value = newVal;
  }
});

http.get("/api/group").then((res) => {
  if (res.data) {
    // Attempting to flatten the tree for a simpler premium menu or keep it, el-tree is less beautiful.
    // For now we assume res.data is an array of items. If it's a tree, we flatten it.
    let list = [];
    const traverse = (items) => {
      items.forEach(node => {
        list.push(node);
        if(node.children) traverse(node.children);
      });
    }
    traverse(res.data);
    data.value = list;
  }
});

const handleMenuSelect = function (index) {
  if (index && index.startsWith("settings.")) {
    const section = index.slice("settings.".length);
    router.push({ name: "settings-" + section });
    return;
  }
  const selected = data.value.find(d => d.tag === index);
  if (selected) {
    groupStore.name = selected.label;
    groupStore.tag = selected.tag;
    router.push({ name: "list" });
  }
};

const logout = function () {
  http.post("/api/logout", {}).then(() => {
    location.reload();
  });
};
</script>

<style scoped>
.sidebar-main {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: linear-gradient(180deg, var(--pm-sidebar-grad-start) 0%, var(--pm-sidebar-grad-end) 100%);
  animation: pm-rise-in 0.4s var(--pm-ease-out);
}

.brand {
  padding: 18px 20px 8px;
}

.brand-link {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.brand-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--pm-primary-color);
  box-shadow: 0 0 0 6px rgba(0, 113, 227, 0.14);
  animation: pm-soft-pulse 2.6s ease-in-out infinite;
}

.brand-text {
  font-size: 19px;
  font-weight: 600;
  color: var(--pm-text-primary);
  letter-spacing: -0.02em;
}

.search-box {
  padding: 12px 18px 16px;
}

.custom-search :deep(.el-input__wrapper) {
  border-radius: 999px;
  background-color: var(--pm-surface-solid);
}

.custom-search :deep(.el-input__wrapper:hover) {
  background-color: var(--pm-bg-secondary);
  box-shadow: 0 0 0 1px var(--pm-border-color) inset;
}

.custom-search :deep(.el-input__wrapper.is-focus) {
  background-color: var(--pm-bg-secondary);
  box-shadow: 0 0 0 1px var(--pm-primary-color) inset;
}

.menu-container {
  flex-grow: 1;
  overflow-y: auto;
  padding: 0 10px;
}

.sidebar-menu {
  border-right: none;
  background: transparent;
}

.sidebar-menu :deep(.el-menu-item) {
  height: 42px;
  line-height: 42px;
  border-radius: 999px;
  margin-bottom: 4px;
  color: var(--pm-text-secondary);
  font-weight: 500;
  transition: transform 0.2s var(--pm-ease-out), background-color 0.2s;
}

.sidebar-menu :deep(.el-menu-item:hover) {
  background-color: var(--pm-bg-hover);
  color: var(--pm-text-primary);
  transform: translateX(2px);
}

.sidebar-menu :deep(.el-menu-item.is-active) {
  background: linear-gradient(90deg, #eaf3ff 0%, #f2f7ff 100%);
  color: var(--pm-primary-color);
  font-weight: 600;
}

.menu-label {
  font-size: 14px;
}

.sidebar-footer {
  padding: 14px 16px 18px;
  border-top: 1px solid var(--pm-border-color);
  margin-top: auto;
}

.logout-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  padding: 10px 14px;
  font-size: 14px;
  font-weight: 500;
  color: var(--pm-text-secondary);
  border-radius: 14px;
  background: var(--pm-surface-glass);
  border: 1px solid var(--pm-border-color);
  cursor: pointer;
  transition: all 0.2s ease;
}

.logout-btn .el-icon {
  font-size: 18px;
}

.logout-btn:hover {
  background-color: var(--el-color-danger-light-9);
  color: var(--el-color-danger);
  border-color: var(--el-color-danger-light-5);
  transform: translateY(-1px);
}
</style>