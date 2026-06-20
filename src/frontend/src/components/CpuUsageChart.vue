<template>
    <v-card class="pb-2" :loading="loading">
        <v-card-title>
            <div class="row no-gutters align-center">
                <div class="col">CPU Usage (%period%)</div>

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
      loading: false
    }
  },

  computed: {
  },

  created() {
    this.fetchChartData();
  },

  methods: {
    fetchChartData() {
      this.loading = true;
      window.adminapi.get('/v1/system/cpu-usage')
        .then(response => {
          this.chartData = response.data;
        })
        .finally(() => {
          this.loading = false;
        })
    },
    refresh() {

    },
  },

  components: {
    BarChart,
  }
}
</script>
