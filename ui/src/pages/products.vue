<template>
  <v-dialog v-model="dialog" max-width="560" :retain-focus="false" scrollable>
    <NewProductForm @close="dialog = false" @created="onProductCreated" />
  </v-dialog>

  <v-dialog v-model="editDialog" max-width="760" :retain-focus="false" scrollable>
    <EditProductForm
      v-if="editDialog"
      :product-id="editId"
      @close="editDialog = false"
      @deleted="onProductChanged"
      @saved="onProductChanged"
    />
  </v-dialog>

  <v-dialog v-model="variantPickDialog" max-width="560" :retain-focus="false" scrollable>
    <VariantPickDialog v-if="variantPickDialog" @close="variantPickDialog = false" />
  </v-dialog>

  <div class="page-root">
    <v-card class="products-card" flat>
      <v-card-title class="page-heading d-flex flex-wrap align-center ga-3 px-4 py-3">
        <v-icon icon="mdi-package-variant" />
        <span>{{ t('Products') }}</span>
        <v-spacer />
        <v-text-field
          v-model="search"
          class="products-search"
          clearable
          density="compact"
          hide-details
          :label="t('Search products')"
          prepend-inner-icon="mdi-magnify"
          variant="outlined"
        />
        <v-badge
          color="primary"
          :content="activeFilterCount"
          :model-value="activeFilterCount > 0"
        >
          <v-btn
            prepend-icon="mdi-filter-variant"
            :text="t('Filters')"
            variant="tonal"
            @click="filterMenu = true"
          />
        </v-badge>
        <v-btn
          v-if="canEdit"
          :loading="importing"
          prepend-icon="mdi-file-delimited-outline"
          :text="t('Import CSV')"
          variant="tonal"
          @click="fileInput?.click()"
        />
        <input
          ref="fileInput"
          accept=".csv,text/csv"
          hidden
          type="file"
          @change="onFilePicked"
        >
        <v-btn
          v-if="canEdit"
          prepend-icon="mdi-palette"
          :text="t('Colour/size on scan')"
          variant="tonal"
          @click="variantPickDialog = true"
        />
        <v-btn
          v-if="canEdit"
          color="primary"
          prepend-icon="mdi-plus"
          :text="t('Add Product')"
          variant="flat"
          @click="dialog = true"
        />
      </v-card-title>
      <v-divider />

      <!-- Filters apply as they change: nothing to discard. -->
      <v-dialog v-model="filterMenu" max-width="640" scrollable>
        <v-card data-no-discard-guard>
          <v-card-title class="d-flex align-center ga-2">
            <v-icon icon="mdi-filter-variant" size="20" />
            <span class="text-h6">{{ t('Filter Products') }}</span>
            <v-chip
              v-if="activeFilterCount > 0"
              class="ms-1"
              color="primary"
              size="small"
              :text="t('{n} active', { n: activeFilterCount })"
              variant="tonal"
            />
            <v-spacer />
            <v-btn icon="mdi-close" size="small" variant="text" @click="filterMenu = false" />
          </v-card-title>
          <v-divider />

          <v-card-text class="py-4">
            <div class="text-caption text-medium-emphasis mb-1">{{ t('Status') }}</div>
            <v-btn-toggle
              v-model="statusFilter"
              class="mb-5"
              color="primary"
              density="compact"
              divided
              mandatory
              variant="outlined"
            >
              <v-btn value="all">{{ t('All') }}</v-btn>
              <v-btn value="active">{{ t('Active') }}</v-btn>
              <v-btn value="inactive">{{ t('Inactive') }}</v-btn>
            </v-btn-toggle>

            <v-checkbox
              v-model="hasVariants"
              class="mb-2"
              color="primary"
              density="compact"
              hide-details
              :label="t('Has variants')"
            />

            <v-checkbox
              v-model="fromPhoto"
              class="mb-2"
              color="primary"
              density="compact"
              hide-details
              :label="t('From photo (made by the label reader)')"
            />

            <div class="text-caption text-medium-emphasis mb-1">{{ t('Created between') }}</div>
            <div class="d-flex flex-wrap ga-3 mb-5">
              <DateRangePicker v-model:from="createdFrom" v-model:to="createdTo" clearable :empty-label="t('Any time')" />
            </div>

            <template v-if="attributeTypes.length > 0">
              <div class="text-caption text-medium-emphasis mb-1">{{ t('Attributes') }}</div>
              <div class="d-flex flex-wrap ga-3">
                <v-select
                  v-for="t in attributeTypes"
                  :key="t.name"
                  v-model="attrSelections[t.name]"
                  chips
                  class="attr-select"
                  clearable
                  closable-chips
                  density="compact"
                  hide-details
                  item-title="value"
                  item-value="id"
                  :items="valuesByType[t.name] || []"
                  :label="labelize(t.name)"
                  multiple
                  variant="outlined"
                />
              </div>
            </template>
          </v-card-text>

          <v-divider />
          <v-card-actions class="px-4">
            <v-btn
              :disabled="activeFilterCount === 0"
              :text="t('Clear all')"
              variant="text"
              @click="clearFilters"
            />
            <v-spacer />
            <v-btn color="primary" :text="t('Done')" variant="flat" @click="filterMenu = false" />
          </v-card-actions>
        </v-card>
      </v-dialog>

      <ProductsTable
        ref="productsTableRef"
        :filters="filters"
        :search="search"
        @edit="openEdit"
      />
    </v-card>
  </div>
</template>

<script setup lang="ts">
  import { computed, onMounted, reactive, ref } from 'vue'
  import EditProductForm from '@/components/Forms/EditProductForm.vue'
  import NewProductForm from '@/components/Forms/NewProductForm.vue'
  import ProductsTable from '@/components/ProductsTable.vue'
  import VariantPickDialog from '@/components/VariantPickDialog.vue'
  import { useAttributes } from '@/composables/useAttributes'
  import { useNotify } from '@/composables/useNotify'
  import { usePageAccess } from '@/composables/usePageAccess'
  import { useProducts } from '@/composables/useProducts'
  import { t } from '@/i18n'

  // Read-only roles keep the page but lose add/edit/delete (see usePageAccess).
  const { canEdit } = usePageAccess()

  const dialog = ref(false)
  const variantPickDialog = ref(false)
  const search = ref('')
  const productsTableRef = ref(null)

  const editDialog = ref(false)
  const editId = ref(null)

  function openEdit (product) {
    if (!canEdit.value) return
    editId.value = product.id
    editDialog.value = true
  }

  function onProductCreated ({ keepOpen = false } = {}) {
    if (!keepOpen) dialog.value = false
    productsTableRef.value?.reload()
  }

  function onProductChanged () {
    editDialog.value = false
    productsTableRef.value?.reload()
  }

  // ---- CSV import ----------------------------------------------------------
  // Columns: code, name, price (USD), optional description. The server
  // rejects the whole file if any row is bad, and skips codes that exist.
  const { importCsv } = useProducts()
  const notify = useNotify()
  const fileInput = ref(null)
  const importing = ref(false)

  async function onFilePicked (event) {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) return
    importing.value = true
    try {
      const res = await importCsv(file)
      const skipped = res?.skipped ?? []
      let message = t('Imported {count} products.', { count: res?.created ?? 0 })
      if (skipped.length > 0) {
        message += ` ${t('Skipped {count} that already exist: {names}', { count: skipped.length, names: skipped.join(', ') })}`
      }
      notify.success(message)
      productsTableRef.value?.reload()
    } catch (error) {
      notify.error(error.message)
    } finally {
      importing.value = false
    }
  }

  // ---- filters -----------------------------------------------------------
  const { types, valuesByType, fetchAll } = useAttributes()
  onMounted(() => fetchAll())

  const attributeTypes = computed(() => types.value)
  const attrSelections = reactive({})

  const filterMenu = ref(false)
  const statusFilter = ref('all')
  const hasVariants = ref(false)
  const fromPhoto = ref(false)
  const createdFrom = ref(null)
  const createdTo = ref(null)

  function labelize (name) {
    if (!name) return ''
    return name.replace(/-/g, ' ').replace(/\b\w/g, c => c.toUpperCase())
  }

  const selectedAttributeIds = computed(() =>
    Object.values(attrSelections).flat().filter(Boolean),
  )

  const filters = computed(() => ({
    is_active: statusFilter.value === 'all' ? null : statusFilter.value === 'active',
    has_variants: hasVariants.value ? true : null,
    source: fromPhoto.value ? 'label_photo' : null,
    created_from: createdFrom.value || null,
    created_to: createdTo.value || null,
    attribute_value_ids: selectedAttributeIds.value,
  }))

  const activeFilterCount = computed(() => {
    let n = 0
    if (statusFilter.value !== 'all') n++
    if (hasVariants.value) n++
    if (fromPhoto.value) n++
    if (createdFrom.value) n++
    if (createdTo.value) n++
    n += selectedAttributeIds.value.length
    return n
  })

  function clearFilters () {
    statusFilter.value = 'all'
    hasVariants.value = false
    fromPhoto.value = false
    createdFrom.value = null
    createdTo.value = null
    for (const key of Object.keys(attrSelections)) attrSelections[key] = []
  }
</script>

<style scoped>
.page-root {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
}
.products-card {
  flex: 1 1 auto;
  min-height: 0;
  overflow-y: auto;
}
.products-search {
  max-width: 320px;
  min-width: 220px;
}
.date-field {
  max-width: 170px;
}
.attr-select {
  min-width: 200px;
  max-width: 240px;
}
</style>
