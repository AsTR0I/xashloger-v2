<template>
    <div>
        <v-row>
            <v-col cols="auto" sm="4">
                <cpu-usage-chart />
            </v-col>
            <v-col cols="auto" sm="4">
                <mem-usage-chart />
            </v-col>
        </v-row>
    </div>
</template>

<script>
import { mapState, mapMutations } from "vuex";
import _ from "lodash"

import EmptyState from '@/components/EmptyState.vue';
import CpuUsageChart from "@/components/CpuUsageChart.vue"
import MemUsageChart from "@/components/MemUsageChart.vue";


export default {
    name: "AdminDashboard",
    data() {
        return {
            loading: false,
        }
    },
    components: {
        EmptyState,
        CpuUsageChart,
        MemUsageChart,
    }
}
</script>
