<template>
    <div class="text-center py-12">
        <div class="mb-4">
            <span
                v-if="iconAlt"
                v-html="iconAlt"
                :style="{ width: size + 'px', height: size + 'px', display: 'inline-block' }"
            ></span>
            <v-icon v-else :size="size" color="grey lighten-2">
                {{ icon }}
            </v-icon>
        </div>
        <div class="c-empty__caption">
            <slot>No data available</slot>
        </div>
    </div>
</template>

<script>
export default {
  name: 'EmptyState',

  props: {
    size: {
      type: Number,
      default: 128
    },
    icon: {
      type: String,
      default: 'phone_disabled'
    },
    iconAlt: {
      type: String,
    }
  }
}
</script>
