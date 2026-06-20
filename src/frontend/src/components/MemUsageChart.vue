<template>
    <v-card class="pb-2" :loading="loading">
        <v-card-title>
            <div class="row no-gutters align-center">
                <div class="col">Mem Usage</div>

                <div class="col-auto">
                    <v-btn icon title="Обновить" @click="refresh">
                        <v-icon>refresh</v-icon>
                    </v-btn>
                </div>
            </div>
        </v-card-title>

        <pie-chart :options="options" :chart-data="chartData" />

        <v-card-text class="pt-2 text-center">
            <strong>Used:</strong> {{ usedMb }} MB / <strong>Free:</strong>
            {{ freeMb }} MB
        </v-card-text>
    </v-card>
</template>

<script>
import PieChart from '@/components/charts/PieChart';

const options = {
  responsive: true,
  maintainAspectRatio: false,
  legend: {
    position: 'bottom',
    labels: {
      padding: 20,
      font: {
        size: 14
      }
    }
  },
  tooltips: {
    callbacks: {
      label: function(tooltipItem, data) {
        const dataset = data.datasets[tooltipItem.datasetIndex]
        const value = dataset.data[tooltipItem.index]
        const total = dataset.data.reduce((a, b) => a + b, 0)
        const percentage = ((value / total) * 100).toFixed(1)
        const label = data.labels[tooltipItem.index]
        return `${label}: ${value} MB (${percentage}%)`
      }
    },
    bodyFontSize: 16,
    titleFontSize: 0
  },
}

export default {
  name: 'MemUsageChart',

  data() {
    return {
      options,
      chartData: {
        labels: [],
        datasets: [],
		    total: 0
      },
      usedMb: 0,
      freeMb: 0,
      loading: false
    }
  },

  computed: {
    usedColor() {
      return this.$vuetify.theme.themes.light.error;
    },
    freeColor() {
      return this.$vuetify.theme.themes.light.secondary;
    }
  },

  created() {
    this.fetchChartData();
  },

  methods: {
    fetchChartData() {
      this.loading = true;
      window.adminapi.get('/v1/system/mem-usage')
        .then(response => {
          let data = response.data

          this.usedMb = data.used_mb
          this.freeMb = data.free_mb


          this.chartData = {
            labels: ["Used", "Free"],
            datasets: [
                {
                    data: [data.used_mb, data.free_mb],
                    backgroundColor: [
                        this.usedColor,
                        this.freeColor,
                    ],
                    borderWidth: 1,
                },
            ],
          };
        })
        .finally(() => {
          this.loading = false;
        })
    },
    refresh() {
      this.fetchChartData();
    },
  },

  components: {
    PieChart,
  }
}
</script>
