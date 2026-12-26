<script setup>
import { onMounted, reactive, ref } from 'vue'
import { adminApi } from '@/services/api'
import { useUiStore } from '@/stores/ui'
import { useSubmit } from '@/composables/useAsync'
import { formatDateTime } from '@/utils/format'
import NestSpaceId from '@/components/common/NestSpaceId.vue'

/**
 * The NestSpace team. Only an administrator opens employee accounts and
 * decides which parts of the admin console each employee may use; nobody
 * can sign up as an employee, and an employee cannot change their own access.
 */
const ui = useUiStore()

const modules = ref([])
const employees = ref([])
const loading = ref(true)

const blank = () => ({ full_name: '', email: '', mobile: '', password: '', modules: [] })
const form = reactive(blank())

// The employee whose modules are being changed, and the ticked modules.
const editing = ref(null)
const editModules = ref([])

async function load() {
  loading.value = true
  try {
    const [m, e] = await Promise.all([adminApi.modules(), adminApi.employees()])
    modules.value = m.data || []
    employees.value = e.data || []
  } catch (err) {
    ui.error(err.message)
  } finally {
    loading.value = false
  }
}

const create = useSubmit(() => adminApi.createEmployee(form), {
  successMessage: 'Employee account created',
  onSuccess: async () => {
    Object.assign(form, blank())
    await load()
  },
})

function moduleLabel(code) {
  return modules.value.find((m) => m.code === code)?.label || code
}

function startEdit(employee) {
  editing.value = employee.id
  editModules.value = [...(employee.modules || [])]
}

const saveModules = useSubmit(() => adminApi.setEmployeeModules(editing.value, editModules.value), {
  successMessage: 'Access updated',
  onSuccess: async () => {
    editing.value = null
    await load()
  },
})

onMounted(load)
</script>

<template>
  <div class="layout">
    <section class="panel">
      <div class="panel-head"><h3>Add an employee</h3></div>
      <p class="small muted">
        The employee signs in with this email and password, and sees only the modules you tick. Ask them to change
        the password after their first sign-in.
      </p>
      <div v-if="create.error.value" class="alert alert-error mb-2">{{ create.error.value }}</div>

      <form @submit.prevent="create.submit()">
        <label class="field">
          <span class="label">Full name <span class="req">*</span></span>
          <input v-model="form.full_name" class="input" required minlength="2" maxlength="255" />
        </label>
        <label class="field">
          <span class="label">Email <span class="req">*</span></span>
          <input v-model="form.email" class="input" type="email" required autocomplete="off" />
        </label>
        <label class="field">
          <span class="label">Mobile <span class="req">*</span></span>
          <input v-model="form.mobile" class="input" type="tel" required inputmode="numeric" maxlength="13" />
        </label>
        <label class="field">
          <span class="label">Temporary password <span class="req">*</span></span>
          <input v-model="form.password" class="input" type="password" required minlength="8" maxlength="72" autocomplete="new-password" />
          <span class="field-hint">At least 8 characters.</span>
        </label>

        <fieldset class="field modules">
          <legend class="label">Modules this employee can use</legend>
          <label v-for="m in modules" :key="m.code" class="check">
            <input v-model="form.modules" type="checkbox" :value="m.code" />
            {{ m.label }}
          </label>
          <span class="field-hint">Employees, roles, site settings and the audit log stay with administrators.</span>
        </fieldset>

        <button class="btn btn-primary btn-block" type="submit" :disabled="create.submitting.value">
          {{ create.submitting.value ? 'Creating…' : 'Create employee account' }}
        </button>
      </form>
    </section>

    <section class="panel">
      <div class="panel-head">
        <h3>Employees</h3>
        <span class="tiny muted">{{ employees.length }} total</span>
      </div>

      <p v-if="loading" class="muted small">Loading…</p>
      <p v-else-if="!employees.length" class="muted small">No employees yet.</p>

      <ul v-else class="list">
        <li v-for="emp in employees" :key="emp.id" class="emp">
          <div class="emp-head">
            <div class="who">
              <strong>{{ emp.full_name }}</strong>
              <span class="tiny muted">{{ emp.email }} · {{ emp.mobile }}</span>
              <span v-if="emp.status !== 'ACTIVE'" class="badge">{{ emp.status }}</span>
            </div>
            <NestSpaceId v-if="emp.nestspace_id" :id="emp.nestspace_id" compact />
          </div>

          <template v-if="editing === emp.id">
            <div class="modules">
              <label v-for="m in modules" :key="m.code" class="check">
                <input v-model="editModules" type="checkbox" :value="m.code" />
                {{ m.label }}
              </label>
            </div>
            <div v-if="saveModules.error.value" class="alert alert-error">{{ saveModules.error.value }}</div>
            <div class="actions">
              <button class="btn btn-primary btn-sm" :disabled="saveModules.submitting.value" @click="saveModules.submit()">
                Save access
              </button>
              <button class="btn btn-ghost btn-sm" @click="editing = null">Cancel</button>
            </div>
          </template>
          <template v-else>
            <div class="chips">
              <span v-for="code in emp.modules || []" :key="code" class="chip">{{ moduleLabel(code) }}</span>
              <span v-if="!(emp.modules || []).length" class="tiny muted">No modules yet: this employee can only see their account details.</span>
            </div>
            <div class="actions">
              <span v-if="emp.last_login_at" class="tiny muted">Last sign-in {{ formatDateTime(emp.last_login_at) }}</span>
              <button class="btn btn-ghost btn-sm" @click="startEdit(emp)">Change access</button>
            </div>
          </template>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.layout { display: grid; grid-template-columns: 360px 1fr; gap: 20px; align-items: start; }
.modules { border: 0; padding: 0; margin: 0 0 12px; display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 6px 12px; }
.modules legend { margin-bottom: 6px; }
.check { display: flex; align-items: center; gap: 8px; font-size: 0.9rem; cursor: pointer; }
.list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 12px; }
.emp { border: 1px solid var(--ink-200); border-radius: var(--radius); padding: 12px; display: flex; flex-direction: column; gap: 10px; }
.emp-head { display: flex; justify-content: space-between; align-items: flex-start; gap: 10px; flex-wrap: wrap; }
.who { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chip { background: var(--brand-50); color: var(--brand-800); border: 1px solid var(--ink-200); border-radius: 999px; padding: 2px 10px; font-size: 0.8rem; }
.actions { display: flex; align-items: center; justify-content: flex-end; gap: 10px; flex-wrap: wrap; }
.badge { align-self: flex-start; font-size: 0.72rem; background: var(--ink-100); border-radius: 4px; padding: 1px 6px; }

@media (max-width: 900px) {
  .layout { grid-template-columns: 1fr; }
}
</style>
