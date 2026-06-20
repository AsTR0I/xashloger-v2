<template>
    <v-select
        :label="label"
        :rules="rules"
        :required="required"
        :loading="loading"
        :items="servers"
        :disabled="disabled"
        :value="value"
        :clearable="clearable"
        :returnObject="returnObject"
        @change="onChange"
    />
</template>

<script>
import adminapi from "@/adminapi";

export default {
  name: 'HldsServerSelect',

  props: {
    label: String,
    required: {
      type: Boolean,
      default: false,
    },
    clearable: {
      type: Boolean,
      default: false,
    },
    disabled: {
      type: Boolean,
      default: false,
    },
    rules: {
      type: Array,
      default: () => [],
    },
    value: {
      type: String|null,
      required: true
    },
    returnObject: false,
  },

  data() {
    return {
      loading: false,
      servers: [],
    }
  },

  created() {
    this.fetchHldsServers();
  },

  methods: {
    onChange(type) {
      this.$emit('input', type);
    },
    fetchHldsServers() {
      this.loading = true;
      adminapi.get('/v1/servers-select')
        .then(response => {
          this.servers = response.data.data;
        })
        .finally(() => {
          this.loading = false;
        });
    },
  }
}
</script>
