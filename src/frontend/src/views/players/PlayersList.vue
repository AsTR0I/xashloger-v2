<template>
    <div>
        <v-row align="center" class="mb-0">
            <v-col cols="auto">
                <h1 class="headline font-weight-medium">Players</h1>
            </v-col>
            <v-col class="grey--text">
                {{ players.meta.total }}
            </v-col>
            <v-spacer />

            <v-col cols="auto">
                <v-btn @click="refresh()" icon>
                    <v-icon>refresh</v-icon>
                </v-btn>
            </v-col>
        </v-row>

        <v-card :loading="loading" class="mb-3">
            <v-card-text>
                <v-row class="my-0">
                    <v-col cols="12" md="8" class="py-0">
                        <v-text-field
                            :value="filter.search"
                            label="Player"
                            clearable
                            @input="updateFilterSearch"
                        />
                    </v-col>
                    <v-col cols="12" md="4" class="py-0">
                        <!-- тут пока-что просто заглушка -->
                        <v-select
                            :value="period"
                            :items="periods"
                            :disabled="loading"
                            label="Period"
                            clearable
                            @change="updatePeriod"
                        />
                    </v-col>
                </v-row>
            </v-card-text>

            <v-data-table
                v-if="players.data.length"
                :headers="headers"
                :items="players.data"
                :items-per-page="-1"
                item-key="id"
                hide-default-footer
            >
                <template v-slot:item.kd="{ item }">
                    <span :class="getKdClass(item.kd)">
                        {{ formatKd(item.kd) }}
                    </span>
                </template>
            </v-data-table>
        </v-card>

        <v-row align="center" v-if="players.meta.last_page > 1" no-gutters>
            <v-col>
                <v-pagination
                    v-if="players.meta.last_page > 1"
                    :value="players.meta.current_page"
                    :length="players.meta.last_page"
                    :total-visible="7"
                    @input="changePage"
                />
            </v-col>
        </v-row>

        <empty-state
            icon="data_array"
            v-if="!loading && !players.data.length"
        />
    </div>
</template>

<script>
import { fetchPlayers } from "./PlayersRepository";
import { mapState, mapMutations } from "vuex";
import EmptyState from '@/components/EmptyState.vue';

import _ from "lodash"

export default {
    name: "PlayersList",
    data() {
        return {
            loading: false,
            loadingTimeout: null,
            headers: [
                {
                    text: "#",
                    value: "number",
                    sortable: false,
                },
                {
                    text: "Name",
                    value: "name",
                    sortable: false,
                },
                {
                    text: "Frags",
                    value: "frags",
                    sortable: false,
                },
                {
                    text: "Deaths",
                    value: "deaths",
                    sortable: false,
                },
                {
                    text: "KD",
                    value: "kd",
                    sortable: false,
                },
            ],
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
            players:{
                data: [],
                meta: {
                    current_page: 1,
                    from: 1,
                    last_page: 1,
                    path: null,
                    per_page: 50,
                    to: 0,
                    total: 0,
                },
            }
        }
    },
    computed: {
        ...mapState("players", [
            "currentPage",
            "filter",
            "period",
        ]),
    },

    methods: {
        ...mapMutations("players", [
            "updateCurrentPage",
            "updateFilterSearch",
            "updatePeriod"
        ]),
        fetchPlayers(params) {
            this.loading = true;
            return fetchPlayers(params)
                .then((players) => {
                    this.players = players;
                })
                .finally(() => {
                    this.loading = false;
                });
        },
        searchPlayer: _.debounce(function(params) {
            this.loading = true;
            if (this.loadingTimeout) {
                clearTimeout(this.loadingTimeout);
                this.loadingTimeout = null;
            }

            this.loadingTimeout = setTimeout(() => {
                fetchPlayers(params)
                    .then((players) => {
                        this.players = players;
                    })
                    .finally(() => {
                        this.loading = false;
                    });
            }, 1000)
        },750),

        refresh() {
            this.fetchPlayers(Object.assign({}, this.filter, { period: this.period }, { page: 1 }));
        },

        changePage(page) {
            this.$vuetify.goTo("#app");
            this.fetchPlayers(Object.assign({}, this.filter, { period: this.period }, { page }));
            this.updateCurrentPage(page);
        },

        formatKd(kd) {
            if (!kd && kd !== 0) return '-';
            if (typeof kd === 'number') {
                return kd.toFixed(2);
            }
            return kd;
        },

        getKdClass(kd) {
            const value = parseFloat(kd);
            if (isNaN(value)) return '';

            if (value >= 2.0) {
                return 'kd-excellent'; // Отличный KD
            } else if (value >= 1.5) {
                return 'kd-great'; // Хороший KD
            } else if (value >= 1.0) {
                return 'kd-good'; // Средний KD
            } else if (value >= 0.8) {
                return 'kd-average'; // Ниже среднего
            } else if (value >= 0.5) {
                return 'kd-poor'; // Плохой KD
            } else {
                return 'kd-bad'; // Очень плохой KD
            }
        }

    },
    mounted() {
        this.fetchPlayers(Object.assign({}, this.filter, { period: this.period }, { page: this.currentPage }));
    },
    watch: {
        filter: {
            deep: true,
            handler() {
                this.searchPlayer(Object.assign({}, this.filter, { period: this.period }, { page: 1 }));
            },
        },
        period: {
            deep: true,
            handler() {
                this.searchPlayer(Object.assign({}, this.filter, { period: this.period }, { page: 1 }));
            }
        }
    },
    components: {
        EmptyState,
    }
}
</script>

<style scoped>
.kd-excellent {
    color: #3dc642;
    font-weight: bold;
    text-shadow: 0 0 1px rgba(0,0,0,0.1);
}

.kd-great {
    color: #94d54b;
    font-weight: bold;
}

.kd-good {
    color: #82ae50;
    font-weight: 500;
}

.kd-average {
    color: #ff9800;
}

.kd-poor {
    color: #f44336;
}

.kd-bad {
    color: #d32f2f;
    font-weight: bold;
}
</style>
