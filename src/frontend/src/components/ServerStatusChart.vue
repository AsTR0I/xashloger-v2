<template>
    <v-card class="pb-2" :loading="loading">
        <v-card-title>
            <div class="row no-gutters align-center">
                <div class="col">Server Status</div>

                <div class="col-auto">
                    <v-btn icon title="Обновить" @click="refresh">
                        <v-icon>refresh</v-icon>
                    </v-btn>
                </div>
            </div>
        </v-card-title>

        <bar-chart
            style="height: 250px"
            :options="options"
            :chart-data="chartData"
        />

        <v-list dense>
            <v-list-item
                v-for="server in servers"
                :key="server.addr"
                class="py-0"
            >
                <div class="d-flex justify-space-between w-100">
                    <span> {{ server.server }} ({{ server.addr }}) </span>
                </div>
                <v-spacer />
                <div class="d-flex justify-space-between w-100">
                    <span> online {{ server?.players?.length ?? 0 }}/16 </span>
                </div>
            </v-list-item>
        </v-list>
    </v-card>
</template>

<script>
import BarChart from '@/components/charts/BarChart';

const options = {
  responsive: true,
  maintainAspectRatio: false,
  legend: {
    position: 'bottom'
  },
  scales: {
    xAxes: [{
      gridLines: {
        display: false
      }
    }],
    yAxes: [{
      display: true,
      ticks: {
        beginAtZero: true,
        stepSize: 1,
        callback: function(value) {
          return value;
        }
      }
    }]
  }
}

export default {
  name: 'ServerStatusChart',

  data() {
    return {
      options,
    }
  },

  props: {
    servers: {
      type: Array,
      default: () => []
    },
    loading: Boolean
  },

  computed: {
    primaryColor() {
      return this.$vuetify.theme.themes.light.secondary;
    },
    chartData() {
      return {
        labels: this.servers.map(
          s => `${s.server} (${s.addr})`
        ),
        datasets: [
          {
            label: 'Players',
            data: this.servers.map(
              s => s.players?.length || 0
            ),
            backgroundColor: [
              this.primaryColor
            ]
          }
        ]
      }
    }
  },

  methods: {
    refresh() {
      this.$emit('refresh')
    }
  },
  components: {
    BarChart,
  }
}
</script>
