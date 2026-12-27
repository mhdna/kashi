<!--
  A discount list's rules (api/discount_rules.go): "Lady + Turkey: 30%",
  "codes starting CA: winter 20%, summer 50%", "everything: Buy 2 get 1
  free" (a deal, 000201, in place of a discount). The first rule a product
  matches decides its discount; saving writes the rules out as the list's
  rows below, and kashi keeps them in step as products change. A row set
  by hand beats the rules.

  Rules sit in named groups (000203) -- "Exclusions", "Winter sale" -- and
  each group and each rule has an on/off switch; one that is off decides
  nothing. Switches, like every other change here, take effect on Save.
-->
<template>
  <div class="px-4 pt-3 pb-1">
    <div class="d-flex align-center ga-2 mb-2">
      <span class="text-subtitle-1 font-weight-medium">{{ t('Rules') }}</span>
      <span class="text-body-2 text-medium-emphasis">{{ t('first match wins, top to bottom') }}</span>
      <v-spacer />
      <template v-if="canEdit">
        <v-chip
          v-if="dirty"
          color="warning"
          size="small"
          :text="t('Not saved')"
          variant="tonal"
        />
        <v-checkbox
          v-if="ruleCount > 0"
          v-model="allOn"
          class="flex-grow-0"
          color="primary"
          density="compact"
          hide-details
          :label="t('All on')"
        />
        <v-btn
          prepend-icon="mdi-plus-box-outline"
          size="small"
          :text="t('Add group')"
          variant="tonal"
          @click="openGroup(-1)"
        />
        <v-btn
          prepend-icon="mdi-plus"
          size="small"
          :text="t('Add rule')"
          variant="tonal"
          @click="openRule(groups.length - 1, -1)"
        />
        <v-btn
          color="primary"
          :disabled="!dirty"
          :loading="saving"
          prepend-icon="mdi-content-save"
          size="small"
          :text="t('Save rules')"
          variant="flat"
          @click="save"
        />
      </template>
    </div>

    <div v-if="loading" class="py-2"><v-progress-linear indeterminate /></div>
    <div v-else-if="groups.length === 0" class="text-body-2 text-medium-emphasis pb-2">
      {{ t('No rules: this list has only the products added below.') }}
    </div>
    <v-table v-else class="rules-table" density="compact">
      <thead>
        <tr>
          <th style="width: 56px" />
          <th style="width: 32px">#</th>
          <th>{{ t('Rule') }}</th>
          <th>{{ t('Matches') }}</th>
          <th class="text-end">{{ t('Discount') }}</th>
          <th class="text-end">{{ t('Products') }}</th>
          <th v-if="canEdit" style="width: 172px" />
        </tr>
      </thead>
      <tbody v-for="(group, g) in groups" :key="`group-${g}`">
        <tr class="group-row">
          <td>
            <v-checkbox
              v-model="group.enabled"
              color="primary"
              density="compact"
              :disabled="!canEdit"
              hide-details
              @update:model-value="dirty = true"
            />
          </td>
          <td colspan="5">
            <span class="font-weight-medium">{{ group.name || t('Untitled group') }}</span>
            <span class="text-body-2 text-medium-emphasis">
              {{ group.rules.length }} {{ group.rules.length === 1 ? t('rule') : t('rules') }}
              <template v-if="!group.enabled">({{ t('off') }})</template>
            </span>
          </td>
          <td v-if="canEdit" class="text-end text-no-wrap">
            <v-btn
              density="comfortable"
              :disabled="g === 0"
              icon="mdi-arrow-up"
              size="small"
              :title="t('Move the group up')"
              variant="text"
              @click="moveGroup(g, -1)"
            />
            <v-btn
              density="comfortable"
              :disabled="g === groups.length - 1"
              icon="mdi-arrow-down"
              size="small"
              :title="t('Move the group down')"
              variant="text"
              @click="moveGroup(g, 1)"
            />
            <v-btn
              density="comfortable"
              icon="mdi-plus"
              size="small"
              :title="t('Add a rule to this group')"
              variant="text"
              @click="openRule(g, -1)"
            />
            <v-btn
              density="comfortable"
              icon="mdi-pencil"
              size="small"
              :title="t('Rename the group')"
              variant="text"
              @click="openGroup(g)"
            />
            <v-btn
              color="error"
              density="comfortable"
              icon="mdi-delete"
              size="small"
              :title="t('Delete the group and its rules')"
              variant="text"
              @click="removeGroup(g)"
            />
          </td>
        </tr>
        <tr
          v-for="(rule, r) in group.rules"
          :key="`rule-${g}-${r}`"
          :class="{ 'rule-off': !group.enabled || !rule.enabled }"
        >
          <td>
            <v-checkbox
              v-model="rule.enabled"
              color="primary"
              density="compact"
              :disabled="!canEdit"
              hide-details
              @update:model-value="dirty = true"
            />
          </td>
          <td class="text-medium-emphasis">{{ ruleNumber(g, r) }}</td>
          <td>{{ rule.name || '-' }}</td>
          <td>
            <div class="d-flex flex-wrap ga-1 py-1">
              <v-chip
                v-for="c in conditionChips(rule)"
                :key="c"
                size="x-small"
                :text="c"
                variant="tonal"
              />
            </div>
          </td>
          <td class="text-end text-no-wrap">{{ discountText(rule) }}</td>
          <td class="text-end text-medium-emphasis">{{ dirty ? '…' : rule.variants }}</td>
          <td v-if="canEdit" class="text-end text-no-wrap">
            <v-btn
              density="comfortable"
              icon="mdi-target"
              size="small"
              :title="t('Only this rule: turn every other rule off')"
              variant="text"
              @click="onlyThis(g, r)"
            />
            <v-btn
              density="comfortable"
              :disabled="r === 0"
              icon="mdi-arrow-up"
              size="small"
              variant="text"
              @click="moveRule(g, r, -1)"
            />
            <v-btn
              density="comfortable"
              :disabled="r === group.rules.length - 1"
              icon="mdi-arrow-down"
              size="small"
              variant="text"
              @click="moveRule(g, r, 1)"
            />
            <v-btn
              density="comfortable"
              icon="mdi-pencil"
              size="small"
              variant="text"
              @click="openRule(g, r)"
            />
            <v-btn
              color="error"
              density="comfortable"
              icon="mdi-delete"
              size="small"
              variant="text"
              @click="removeRule(g, r)"
            />
          </td>
        </tr>
      </tbody>
    </v-table>

    <v-dialog v-model="groupDialog" max-width="420">
      <v-card>
        <v-card-title>{{ editingGroup < 0 ? t('Add group') : t('Rename group') }}</v-card-title>
        <v-card-text>
          <v-text-field
            v-model="groupName"
            autofocus
            density="compact"
            hide-details
            :label="t('Name')"
            :placeholder="t('e.g. Exclusions, Winter sale')"
            variant="outlined"
            @keyup.enter="applyGroup"
          />
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn :text="t('Cancel')" variant="text" @click="groupDialog = false" />
          <v-btn color="primary" :text="t('Done')" variant="flat" @click="applyGroup" />
        </v-card-actions>
      </v-card>
    </v-dialog>

    <v-dialog v-model="ruleDialog" max-width="600">
      <v-card>
        <v-card-title>{{ editing.rule < 0 ? t('Add rule') : t('Edit rule') }}</v-card-title>
        <v-card-text>
          <div class="d-flex ga-3">
            <v-text-field
              v-model="form.name"
              density="compact"
              :label="t('Name')"
              :placeholder="t('e.g. Lady Turkey')"
              variant="outlined"
            />
            <v-select
              v-if="groups.length > 1"
              v-model="form.group"
              density="compact"
              :items="groups.map((group, g) => ({ title: group.name || t('Untitled group'), value: g }))"
              :label="t('Group')"
              style="max-width: 200px"
              variant="outlined"
            />
          </div>
          <p class="text-body-2 text-medium-emphasis mb-3">
            {{ t('A product matches when it fits every box that has something in it; within a box, any one value is enough.') }}
          </p>
          <v-checkbox
            v-model="form.allProducts"
            color="primary"
            density="compact"
            hide-details
            :label="t('Every product (no conditions)')"
          />
          <div v-if="!form.allProducts" class="rule-grid">
            <v-combobox
              v-model="form.code_prefixes"
              chips
              closable-chips
              density="compact"
              hide-details
              :label="t('Code starts with')"
              multiple
              variant="outlined"
            />
            <v-combobox
              v-model="form.except_code_prefixes"
              chips
              closable-chips
              density="compact"
              hide-details
              :label="t('But not codes starting with')"
              multiple
              variant="outlined"
            />
            <v-combobox
              v-model="form.name_words"
              chips
              closable-chips
              density="compact"
              hide-details
              :label="t('Name has the word')"
              multiple
              :placeholder="t('e.g. winter dress')"
              variant="outlined"
            />
            <v-text-field
              v-model="form.overPrice"
              density="compact"
              hide-details
              :label="t('Price above')"
              min="0"
              prefix="$"
              step="0.01"
              type="number"
              variant="outlined"
            />
            <v-text-field
              v-model="form.maxPrice"
              density="compact"
              hide-details
              :label="t('Price up to (at most)')"
              min="0"
              prefix="$"
              step="0.01"
              type="number"
              variant="outlined"
            />
            <v-combobox
              v-for="f in attributeFields"
              :key="f.key"
              v-model="form[f.key]"
              chips
              closable-chips
              density="compact"
              hide-details
              :items="valuesFor(f.attribute)"
              :label="t(f.label)"
              multiple
              variant="outlined"
            />
          </div>

          <v-select
            v-model="form.dealId"
            class="mt-4"
            density="compact"
            hide-details
            :items="dealChoices"
            :label="t('Gives')"
            style="max-width: 280px"
            variant="outlined"
          />
          <p v-if="form.dealId === NO_DISCOUNT" class="text-body-2 text-medium-emphasis mt-2">
            {{ t("These products sell at full price, with no discount and no deal, and the rules below don't apply to them: put this rule above the ones it should keep them out of.") }}
          </p>
          <!-- Every product on a deal is pooled with the others; this is only
               what this rule's products get when they're left outside a set. -->
          <v-text-field
            v-if="form.dealId > 0"
            v-model="form.dealFallback"
            class="mt-4"
            density="compact"
:hint="t('what these get when they\'re not in a full set; empty for the deal\'s own')"
            :label="t('Otherwise')"
            max="100"
            min="0"
            persistent-hint
            :placeholder="dealFallbackPlaceholder"
            style="max-width: 280px"
            suffix="%"
            type="number"
            variant="outlined"
          />
          <div v-if="form.dealId === 0" class="d-flex flex-wrap ga-3 mt-4">
            <v-text-field
              v-model="form.discount"
              density="compact"
:hint="t('0 is the same as No discount')"
              :label="t('Discount')"
              max="100"
              min="0"
              persistent-hint
              style="max-width: 220px"
              suffix="%"
              type="number"
              variant="outlined"
            />
          </div>
          <!-- What a line gets when it is sold as an option: a season the
               product asks, or, with the switch on, the stand it came from. -->
          <div v-if="form.dealId === 0" class="mt-4">
            <v-checkbox
              v-model="form.ask"
              color="primary"
              density="compact"
              hide-details
              :label="t('Ask the cashier which stand it is from')"
            />
            <p class="text-body-2 text-medium-emphasis mb-2">
              {{ form.ask
                ? t('The till shows these choices when one of these products is scanned. The discount above is for tills not updated yet.')
                : t('These apply only to products that already ask at the till, like Summer or Winter.') }}
            </p>
            <div v-for="(row, i) in form.choices" :key="i" class="choice-row mb-2">
              <v-combobox
                v-model="row.option"
                density="compact"
                hide-details
                :items="optionNames"
                :label="form.ask ? t('Stand') : t('Sold as')"
                variant="outlined"
              />
              <v-select
                v-model="row.dealId"
                density="compact"
                hide-details
                :items="choiceGives"
                :label="t('Gives')"
                variant="outlined"
              />
              <v-text-field
                v-if="row.dealId === 0"
                v-model="row.percent"
                density="compact"
                hide-details
                :label="t('Discount')"
                max="100"
                min="0"
                suffix="%"
                type="number"
                variant="outlined"
              />
              <span v-else />
              <v-btn
                density="comfortable"
                icon="mdi-close"
                size="small"
                :title="t('Remove')"
                variant="text"
                @click="form.choices.splice(i, 1)"
              />
            </div>
            <v-btn
              prepend-icon="mdi-plus"
              size="small"
              :text="t('Add a choice')"
              variant="text"
              @click="form.choices.push({ option: '', dealId: 0, percent: '' })"
            />
          </div>
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn :text="t('Cancel')" variant="text" @click="ruleDialog = false" />
          <v-btn
            color="primary"
            :loading="applying"
            :text="t('Done')"
            variant="flat"
            @click="applyRule"
          />
        </v-card-actions>
      </v-card>
    </v-dialog>
  </div>
</template>

<script setup lang="ts">
  import { computed, reactive, ref, watch } from 'vue'
  import { authFetch } from '@/composables/useApi'
  import { useNotify } from '@/composables/useNotify'
  import { API_BASE } from '@/config'
  import { t } from '@/i18n'
  import { choiceRows, choicesPayload, choicesText, wholePercent as percent, typedCents } from '@/utils/discountRule'

  const props = defineProps({
    listId: { type: Number, required: true },
    canEdit: { type: Boolean, default: false },
    saleOptions: { type: Array, default: () => [] },
    deals: { type: Array, default: () => [] },
  })
  const emit = defineEmits(['saved'])
  const notify = useNotify()

  // The product fields a rule can look at, by their attribute name.
  const attributeFields = [
    { key: 'kinds', label: 'Kind', attribute: 'kind' },
    { key: 'categories', label: 'Category', attribute: 'category' },
    { key: 'sub_categories', label: 'Sub-category', attribute: 'sub-category' },
    { key: 'origins', label: 'Origin', attribute: 'origin' },
    { key: 'brands', label: 'Brand', attribute: 'brand' },
  ]
  const CONDITIONS = [
    { key: 'code_prefixes', label: 'Code', fmt: v => `${v}…` },
    { key: 'except_code_prefixes', label: 'Not', fmt: v => `${v}…` },
    { key: 'name_words', label: 'Name', fmt: v => v },
    ...attributeFields.map(f => ({ key: f.key, label: f.label, fmt: v => v })),
  ]

  // [{ name, enabled, rules: [...] }], in order; rules run top to bottom
  // straight through the groups.
  const groups = ref([])
  const loading = ref(false)
  const saving = ref(false)
  const dirty = ref(false)
  const attributeValues = ref([])

  async function request (method, body) {
    const res = await authFetch(`${API_BASE}/discount_lists/${props.listId}/rules`, {
      method,
      headers: body ? { 'Content-Type': 'application/json' } : undefined,
      body: body ? JSON.stringify(body) : undefined,
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(data.error || `Request failed with status ${res.status}`)
    return data.groups ?? []
  }

  async function load () {
    loading.value = true
    try {
      groups.value = await request('GET')
      dirty.value = false
    } catch (error) {
      notify.error(error.message)
    } finally {
      loading.value = false
    }
  }

  async function loadAttributeValues () {
    if (attributeValues.value.length > 0) return
    try {
      const res = await authFetch(`${API_BASE}/attribute_values`)
      const data = await res.json().catch(() => ({}))
      if (res.ok) attributeValues.value = data.values ?? []
    } catch {}
  }

  function valuesFor (attribute) {
    return attributeValues.value
      .filter(v => v.attribute_name === attribute && v.value.trim())
      .map(v => v.value)
  }

  // What a rule gives: no discount at all (full price, and the rules below
  // don't apply -- how exclusions are made), a discount (0), or a deal.
  const NO_DISCOUNT = -1
  const dealChoices = computed(() => [
    { title: t('No discount (full price)'), value: NO_DISCOUNT },
    { title: t('A discount'), value: 0 },
    ...props.deals.map(d => ({ title: d.name, value: d.id })),
  ])

  function hasConditions (rule) {
    return rule.max_price > 0 || rule.over_price > 0
      || CONDITIONS.some(c => c.key !== 'except_code_prefixes' && (rule[c.key] ?? []).length > 0)
  }

  function conditionChips (rule) {
    const chips = CONDITIONS.flatMap(c => (rule[c.key] ?? []).length > 0
      ? [`${t(c.label)}: ${rule[c.key].map(v => c.fmt(v)).join(', ')}`]
      : [])
    if (rule.over_price > 0) chips.push(t('Price: above ${amount}', { amount: rule.over_price / 100 }))
    if (rule.max_price > 0) chips.push(t('Price: up to ${amount}', { amount: rule.max_price / 100 }))
    return hasConditions(rule) ? chips : [t('Every product'), ...chips]
  }

  function discountText (rule) {
    if (rule.deal_id) {
      const name = props.deals.find(d => d.id === rule.deal_id)?.name ?? t('Deal')
      return rule.deal_fallback_percent != null ? `${name}, ${t('otherwise')} ${rule.deal_fallback_percent}%` : name
    }
    const choices = choicesText(rule.options, id => props.deals.find(d => d.id === id)?.name ?? t('Deal'))
    if (rule.ask_options) return t('Asks: {choices}', { choices })
    const plain = rule.discount > 0 ? `${rule.discount}%` : t('No discount')
    return choices ? `${plain}, ${choices}` : plain
  }

  const ruleCount = computed(() => groups.value.reduce((n, group) => n + group.rules.length, 0))

  // A rule's number on the page: counted straight through the groups, as
  // the rules run (and as the API's errors number them).
  function ruleNumber (g, r) {
    return groups.value.slice(0, g).reduce((n, group) => n + group.rules.length, 0) + r + 1
  }

  // On while every group and every rule is; switching it sets them all.
  const allOn = computed({
    get: () => groups.value.every(group => group.enabled && group.rules.every(rule => rule.enabled)),
    set: on => {
      for (const group of groups.value) {
        group.enabled = on
        for (const rule of group.rules) rule.enabled = on
      }
      dirty.value = true
    },
  })

  // Only this rule: every other group off (their rules keep their own
  // switches, so turning a group back on brings back what it had), and in
  // this group every other rule off.
  function onlyThis (g, r) {
    for (const [gi, group] of groups.value.entries()) {
      group.enabled = gi === g
      if (gi === g) {
        for (const [ri, rule] of group.rules.entries()) rule.enabled = ri === r
      }
    }
    dirty.value = true
  }

  function swap (list, i, step) {
    const next = [...list]
    ;[next[i], next[i + step]] = [next[i + step], next[i]]
    return next
  }

  function moveRule (g, r, step) {
    groups.value[g].rules = swap(groups.value[g].rules, r, step)
    dirty.value = true
  }

  function moveGroup (g, step) {
    groups.value = swap(groups.value, g, step)
    dirty.value = true
  }

  function removeRule (g, r) {
    groups.value[g].rules = groups.value[g].rules.filter((_, j) => j !== r)
    dirty.value = true
  }

  function removeGroup (g) {
    groups.value = groups.value.filter((_, j) => j !== g)
    dirty.value = true
  }

  const groupDialog = ref(false)
  const editingGroup = ref(-1)
  const groupName = ref('')

  function openGroup (g) {
    editingGroup.value = g
    groupName.value = g >= 0 ? groups.value[g].name : ''
    groupDialog.value = true
  }

  function applyGroup () {
    const name = groupName.value.trim()
    if (editingGroup.value < 0) groups.value = [...groups.value, { name, enabled: true, rules: [] }]
    else groups.value[editingGroup.value].name = name
    dirty.value = true
    groupDialog.value = false
  }

  const ruleDialog = ref(false)
  // Where the rule being edited is; rule -1 adds one to the group.
  const editing = reactive({ group: -1, rule: -1 })
  const form = reactive({ name: '', discount: '0', choices: [], ask: false, dealId: 0, dealFallback: '', allProducts: false, group: 0, maxPrice: '', overPrice: '' })

  // Options made here, until the page reads them again.
  const madeOptions = ref([])
  const allOptions = computed(() => [...props.saleOptions, ...madeOptions.value.filter(o => !props.saleOptions.some(p => p.id === o.id))])
  const optionNames = computed(() => allOptions.value.map(o => o.name))
  const choiceGives = computed(() => [{ title: t('A discount'), value: 0 }, ...props.deals.map(d => ({ title: d.name, value: d.id }))])

  // A till knows an option by its name and shows them in this order, so the
  // ones made here go after the seasons, first typed first.
  async function createOption (name) {
    const sort_order = Math.max(9, ...allOptions.value.map(o => o.sort_order ?? 0)) + 1
    const res = await authFetch(`${API_BASE}/sale_options`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ name, sort_order }),
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throw new Error(data.error || `Request failed with status ${res.status}`)
    madeOptions.value = [...madeOptions.value, data.sale_option]
  }

  // The deal's own fallback, shown in the empty "Otherwise" field.
  const dealFallbackPlaceholder = computed(() => {
    const deal = props.deals.find(d => d.id === form.dealId)
    return deal?.fallback_percent ? `${deal.fallback_percent} (${t("the deal's own")})` : t("the deal's own")
  })

  function openRule (g, r) {
    loadAttributeValues()
    editing.group = g
    editing.rule = r
    const rule = r >= 0 ? groups.value[g].rules[r] : {}
    form.group = Math.max(g, 0)
    form.name = rule.name ?? ''
    for (const c of CONDITIONS) form[c.key] = [...(rule[c.key] ?? [])]
    form.maxPrice = rule.max_price > 0 ? String(rule.max_price / 100) : ''
    form.overPrice = rule.over_price > 0 ? String(rule.over_price / 100) : ''
    form.discount = String(rule.discount ?? 0)
    // A saved rule giving nothing at all is shown as "No discount".
    const givesNothing = r >= 0 && !rule.deal_id && !rule.discount && (rule.options ?? []).length === 0
    form.dealId = givesNothing ? NO_DISCOUNT : (rule.deal_id ?? 0)
    form.dealFallback = rule.deal_fallback_percent != null ? String(rule.deal_fallback_percent) : ''
    // A saved rule with no conditions is an "every product" one.
    form.allProducts = r >= 0 && !hasConditions(rule)
    form.choices = choiceRows(rule)
    form.ask = Boolean(rule.ask_options)
    ruleDialog.value = true
  }

  const applying = ref(false)

  async function applyRule () {
    const noDiscount = form.dealId === NO_DISCOUNT
    const dealId = noDiscount ? 0 : form.dealId
    const discount = dealId || noDiscount ? 0 : percent(form.discount)
    if (discount === null) {
      notify.error(t('Enter a discount from 0 to 100.'))
      return
    }
    // A rule that is itself a deal, or an exclusion, has no choices.
    const ask = !dealId && !noDiscount && form.ask
    const choices = dealId || noDiscount ? [] : form.choices
    let picked = choicesPayload(choices, allOptions.value, ask)
    if (picked.error) {
      notify.error(t(picked.error, picked.values))
      return
    }
    let dealFallback = null
    if (dealId && String(form.dealFallback).trim() !== '') {
      dealFallback = percent(form.dealFallback)
      if (dealFallback === null) {
        notify.error(t('Enter the "otherwise" percent from 0 to 100, or leave it empty for the deal\'s own.'))
        return
      }
    }
    const old = editing.rule >= 0 ? groups.value[editing.group].rules[editing.rule] : null
    const rule = { id: old?.id ?? 0, name: form.name.trim(), discount, options: picked.options, ask_options: ask, deal_id: dealId, deal_fallback_percent: dealFallback, enabled: old?.enabled ?? true, variants: 0 }
    for (const c of CONDITIONS) {
      rule[c.key] = form.allProducts ? [] : form[c.key].map(v => String(v).trim()).filter(Boolean)
    }
    const maxPrice = form.allProducts ? 0 : typedCents(form.maxPrice)
    const overPrice = form.allProducts ? 0 : typedCents(form.overPrice)
    if (maxPrice === null || overPrice === null) {
      notify.error(t('Enter the price limit in dollars, like 1.11, or leave it empty.'))
      return
    }
    rule.max_price = maxPrice
    rule.over_price = overPrice
    rule.all_products = form.allProducts
    if (!form.allProducts && !hasConditions(rule)) {
      notify.error(t('Give the rule at least one condition: a code start, kind, category, origin, brand or price.'))
      return
    }
    if (picked.missing.length > 0) {
      applying.value = true
      try {
        for (const name of picked.missing) await createOption(name)
      } catch (error) {
        notify.error(error.message)
        return
      } finally {
        applying.value = false
      }
      picked = choicesPayload(choices, allOptions.value, ask)
      rule.options = picked.options
    }
    // The first rule of a list with no groups makes one for it.
    if (groups.value.length === 0) groups.value = [{ name: 'Rules', enabled: true, rules: [] }]
    const target = Math.min(form.group, groups.value.length - 1)
    if (old && target === editing.group) {
      groups.value[target].rules[editing.rule] = rule
    } else {
      if (old) removeRule(editing.group, editing.rule)
      groups.value[target].rules = [...groups.value[target].rules, rule]
    }
    dirty.value = true
    ruleDialog.value = false
  }

  async function save () {
    saving.value = true
    try {
      // A rule with no conditions was made "every product" on purpose (the
      // only way to make one here), so it says so to the API.
      groups.value = await request('PUT', {
        // Ids go back with what was loaded, so the saved groups and rules
        // are updated in place (a new one has none).
        groups: groups.value.map(group => ({
          id: group.id ?? 0,
          name: group.name,
          enabled: group.enabled,
          rules: group.rules.map(r => ({ ...r, all_products: !hasConditions(r) })),
        })),
      })
      dirty.value = false
      notify.success(t('Rules saved: the list below now follows them.'))
      emit('saved')
    } catch (error) {
      notify.error(error.message)
    } finally {
      saving.value = false
    }
  }

  watch(() => props.listId, load, { immediate: true })
</script>

<style scoped>
.rule-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
/* The deal's name can be long: it gets the room, the percent stays narrow. */
.choice-row {
  display: grid;
  grid-template-columns: 1.2fr 1.2fr 110px auto;
  gap: 8px;
  align-items: center;
}
.rules-table td {
  vertical-align: middle;
}
.group-row td {
  background: rgba(var(--v-theme-on-surface), 0.04);
}
/* A rule that is off, or in a group that is off, decides nothing. */
.rule-off td:not(:first-child) {
  opacity: 0.45;
}
</style>
