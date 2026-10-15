import { createRouter, createWebHashHistory } from 'vue-router'
import ListView from '../views/ListView.vue'
import EditerView from '../views/EditerView.vue'
import LoginView from '../views/LoginView.vue'
import EmailDetailView from '../views/EmailDetailView.vue'
import SetupView from '../views/SetupView.vue'
import SecuritySettings from '../components/SecuritySettings.vue'
import GroupSettings from '../components/GroupSettings.vue'
import RuleSettings from '../components/RuleSettings.vue'
import UserManagement from '../components/UserManagement.vue'
import PluginSettings from '../components/PluginSettings.vue'


const router = createRouter({
  history: createWebHashHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: ListView
    },
    {
      path: '/list',
      name: 'list',
      component: ListView
    },
    {
      path: '/editer',
      name: "editer",
      component: EditerView
    },
    {
      path: '/login',
      name: "login",
      component: LoginView
    },
    {
      path: '/setup',
      name: 'setup',
      component: SetupView
    },
    {
      path: '/detail/:id',
      name: "detail",
      component: EmailDetailView
    },
    {
      path: '/settings/security',
      name: 'settings-security',
      component: SecuritySettings
    },
    {
      path: '/settings/group',
      name: 'settings-group',
      component: GroupSettings
    },
    {
      path: '/settings/rule',
      name: 'settings-rule',
      component: RuleSettings
    },
    {
      path: '/settings/user',
      name: 'settings-user',
      component: UserManagement
    },
    {
      path: '/settings/plugin',
      name: 'settings-plugin',
      component: PluginSettings
    }
  ]
})




export {router};