<template>
    <div>
        <v-row>
            <v-col cols="auto" sm="4" class="d-flex">
                <cpu-usage-chart class="flex-grow-1" />
            </v-col>
            <v-col cols="auto" sm="4" class="d-flex">
                <mem-usage-chart class="flex-grow-1" />
            </v-col>
            <v-col cols="auto" sm="4" class="d-flex">
                <server-status-chart
                    class="flex-grow-1"
                    :servers="servers"
                    :loading="loading"
                    @refresh="fetchServersStatuses"
                />
            </v-col>
        </v-row>
        <v-row>
            <v-col cols="8" class="d-flex">
                <server-players-list
                    class="flex-grow-1"
                    :servers="servers"
                    :loading="loading"
                    @refresh="fetchServersStatuses"
                />
            </v-col>
            <v-col cols="4" class="d-flex"> </v-col>
        </v-row>
    </div>
</template>

<script>
import { mapState, mapMutations } from "vuex";
import _ from "lodash"

import EmptyState from '@/components/EmptyState.vue';
import CpuUsageChart from "@/components/CpuUsageChart.vue"
import MemUsageChart from "@/components/MemUsageChart.vue";
import ServerStatusChart from "@/components/ServerStatusChart.vue"
import ServerPlayersList from "@/components/ServerPlayersList.vue";
import fetchServersStatuses from "./AdminRepository.js"

export default {
    name: "AdminDashboard",
    data() {
        return {
            loading: false,
            servers: [],
        }
    },
    components: {
        EmptyState,
        CpuUsageChart,
        MemUsageChart,
        ServerStatusChart,
        ServerPlayersList,
    },

    created() {
        this.fetchServersStatuses()
    },

    methods: {
        fetchServersStatuses() {
            this.loading = true
            return fetchServersStatuses()
                .then((servers) => {
                    this.servers = servers;
                })
                .finally(() => {
                    this.loading = false;
                });
        },
    }
}
</script>
