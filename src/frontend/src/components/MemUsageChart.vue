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

        <pie-chart
            style="height: 250px"
            :options="options"
            :chart-data="chartData"
        />
    </v-card>
</template>

<script>
import PieChart from '@/components/charts/PieChart';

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
  name: 'MemUsageChart',

  data() {
    return {
      options,
      chartData: {
        labels: [],
        datasets: [],
		    total: 0
      },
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
