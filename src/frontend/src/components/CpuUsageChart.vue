<template>
    <v-card class="pb-2" :loading="loading">
        <v-card-title class="d-flex align-center justify-space-between">
            <div class="d-flex align-center" style="gap: 8px;">
                CPU Usage (

                <v-select
                    v-model="period"
                    :items="periods"
                    :disabled="loading"
                    hide-details
                    dense
                    style="max-width: 120px"
                />

                ): {{ avgCpu }}%
            </div>

            <v-btn icon title="Обновить" @click="refresh">
                <v-icon>refresh</v-icon>
            </v-btn>
        </v-card-title>
        <line-chart
            style="height: 250px"
            :options="options"
            :chart-data="chartData"
        />
    </v-card>
</template>

<script>
import LineChart from '@/components/charts/LineChart';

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
      display: true
    }]
  }
}

export default {
  name: 'CpuUsageChart',

  data() {
    return {
      options,
      chartData: {
        labels: [],
        datasets: [],
		    total: 0
      },
      period: "today",
      periods: [{
        value: 'today',
        text: 'Today',
      }, {
        value: 'yesterday',
        text: 'Yesterday',
      }, {
        value: 'week',
        text: 'Week',
      }],
      loading: false
    }
  },

  created() {
    this.fetchChartData(Object.assign({},  { period: this.period }));
  },

  methods: {
    fetchChartData(params) {
      this.loading = true;

      window.adminapi.get('/v1/system/cpu-usage', { params })
        .then(response => {
          const data = response.data;

          this.chartData = {
            labels: data.map(item =>
              new Date(item.timestamp).toLocaleTimeString()
            ),

            datasets: [
              {
                label: 'CPU %',
                data: data.map(item => Number(item.value.toFixed(3))),
                 borderColor: this.usageColor,
                  backgroundColor: 'rgba(33, 150, 243, 0.1)',
                  borderWidth: 2,
                  pointBackgroundColor: this.usageColor,
                  pointBorderColor: this.usageColor,
                  fill: true,
                  tension: 0.4,
              }
            ]
          };
        })
        .finally(() => {
          this.loading = false;
        });
    },
    refresh() {
      this.fetchChartData(Object.assign({},  { period: this.period }));
    },
  },

  computed: {
    periodLabel() {
        const found = this.periods.find(p => p.value === this.period);
        return found ? found.text : this.period;
    },

    avgCpu() {
        if (!this.chartData.datasets.length) return 0;

        const data = this.chartData.datasets[0].data;

        if (!data.length) return 0;

        const sum = data.reduce((a, b) => a + b, 0);

        return (sum / data.length).toFixed(2);
    },

    usageColor() {
      return this.$vuetify.theme.themes.light.secondary;
    }
},

  components: {
    LineChart,
  },

  watch: {
        period: {
            deep: false,
            handler() {
                this.fetchChartData(Object.assign({},  { period: this.period }));
            },
        },
    },
}
</script>
