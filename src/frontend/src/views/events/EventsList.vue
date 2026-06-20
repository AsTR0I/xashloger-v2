<template>
    <div>
        <v-row align="center" class="mb-0">
            <v-col cols="auto">
                <h1 class="headline font-weight-medium">Events</h1>
            </v-col>
            <v-col class="grey--text">
                {{ events.meta.total || 0}}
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
                    <v-col cols="12" md="7" class="py-0">
                        <v-text-field
                            :disabled="loading"
                            v-model="filter.search"
                            label="Player name \ Target \ SourceIP"
                            clearable
                            @input="updateFilterSearch"
                        />
                    </v-col>
                    <v-col cols="12" md="2" class="py-0">
                        <v-select
                            :value="filter.type"
                            :items="types"
                            :disabled="loading"
                            label="Types"
                            clearable
                            @change="updateFilterType"
                        />
                    </v-col>
                    <v-col cols="12" md="3" class="py-0">
                        <hlds-server-select
                            label="Server"
                            :disabled="loading"
                            :value="filter.server"
                            @input="updateFilterServer"
                            :clearable="true"
                        />
                    </v-col>
                </v-row>
            </v-card-text>

            <v-data-table
                v-if="events.data.length"
                :headers="headers"
                :items="events.data"
                :items-per-page="-1"
                item-key="id"
                hide-default-footer
            >
                <!-- header -->
                <template v-slot:header.timestamp="{ header }">
                    {{ header.text }}
                    <v-tooltip top>
                        <template v-slot:activator="{ on }">
                            <v-icon v-on="on" small> help </v-icon>
                        </template>
                        <span>{{ userTimeZone }} tz</span>
                    </v-tooltip>
                </template>

                <template v-slot:header.ttl="{ header }">
                    {{ header.text }}
                    <v-tooltip top>
                        <template v-slot:activator="{ on }">
                            <v-icon v-on="on" small> help </v-icon>
                        </template>
                        <span>{{ userTimeZone }} tz</span>
                    </v-tooltip>
                </template>

                <template v-slot:item.timestamp="{ item }">
                    {{ formatDate(item.timestamp) }}
                </template>

                <template v-slot:item.type="{ item }">
                    <v-chip
                        small
                        :color="getTypeColor(item.type)"
                        text-color="white"
                    >
                        {{ item.type }}
                    </v-chip>
                </template>

                <template v-slot:item.ttl="{ item }">
                    {{ formatDate(item.ttl) }}
                </template>
            </v-data-table>
        </v-card>

        <v-row align="center" v-if="events.meta.last_page > 1" no-gutters>
            <v-col>
                <v-pagination
                    v-if="events.meta.last_page > 1"
                    :value="events.meta.current_page"
                    :length="events.meta.last_page"
                    :total-visible="7"
                    @input="changePage"
                />
            </v-col>
        </v-row>

        <empty-state icon="data_array" v-if="!loading && !events.data.length" />
    </div>
</template>

<script>
import { fetchEvents } from "./EventsRepository";
import { mapState, mapMutations } from "vuex";

import EmptyState from '@/components/EmptyState.vue';
import HldsServerSelect from "@/components/HldsServerSelect.vue";

import _ from "lodash"

export default {
    name: "EventsList",
    data() {
        return {
            loading: false,
            loadingTimeout: null,
            types: [{
                    value: 'connected',
                    text: 'Connected',
                }, {
                    value: 'disconnected',
                    text: 'Disconnected',
                }, {
                    value: 'killed',
                    text: 'Killed',
                }, {
                    value: 'say',
                    text: 'Say',
                }, {
                    value: 'suicide',
                    text: 'Suicide',
                }],
            headers: [
                {
                    text: "#",
                    value: "id",
                    sortable: false,
                },
                {
                    text: "Time",
                    value: "timestamp",
                    sortable: false,
                },
                {
                    text: "Type",
                    value: "type",
                    sortable: false,
                },
                {
                    text: "Player",
                    value: "player",
                    sortable: false,
                },
                {
                    text: "PlayerID",
                    value: "player_id",
                    sortable: false,
                },
                {
                    text: "SteamID",
                    value: "steam_id",
                    sortable: false,
                },
                {
                    text: "Team",
                    value: "team",
                    sortable: false,
                },
                {
                    text: "Target",
                    value: "target",
                    sortable: false,
                },
                {
                    text: "Weapon",
                    value: "weapon",
                    sortable: false,
                },
                {
                    text: "Message",
                    value: "message",
                    sortable: false,
                },
                {
                    text: "ServerIP",
                    value: "server_ip",
                    sortable: false,
                },
                {
                    text: "SourceIP",
                    value: "source_ip",
                    sortable: false,
                },
                {
                    text: "TTL",
                    value: "ttl",
                    sortable: false,
                },
            ],
            events:{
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
        ...mapState("events", [
            "filter",
            "currentPage",
        ]),
        userTimeZone() {
            try {
                return Intl.DateTimeFormat().resolvedOptions().timeZone;
            } catch (e) {
                return 'UTC';
            }
        },
    },

    methods: {
        ...mapMutations("events", [
            "updateCurrentPage",
            "updateFilterType",
            "updateFilterSearch",
            "updateFilterServer",
        ]),
        fetchEvents(params) {
            this.loading = true;
            return fetchEvents(params)
                .then((events) => {
                    this.events = events;
                })
                .finally(() => {
                    this.loading = false;
                });
        },
        searchEvent: _.debounce(function(params) {
            this.loading = true;
            if (this.loadingTimeout) {
                clearTimeout(this.loadingTimeout);
                this.loadingTimeout = null;
            }

            this.loadingTimeout = setTimeout(() => {
                fetchEvents(params)
                    .then((events) => {
                        this.events = events;
                    })
                    .finally(() => {
                        this.loading = false;
                    });
            }, 1000)
        },750),

        refresh() {
            this.fetchEvents(Object.assign({}, this.filter,  { page: 1 }));
        },

        changePage(page) {
            this.$vuetify.goTo("#app");
            this.fetchEvents(Object.assign({}, this.filter,  { page }));
            this.updateCurrentPage(page);
        },

        formatDate(date) {
            if (!date) return '';
            const moment = window.moment;
            if (!moment) return date;
            return moment.utc(date).local().format('YYYY-MM-DD HH:mm:ss');
        },

        getTypeColor(type) {
            const colors = {
                connected: 'success',
                disconnected: 'error',
                killed: 'error',
                suicide: 'warning',
                say: 'info',
            };
            return colors[type] || 'grey';
        },
    },
    mounted() {
        this.fetchEvents(Object.assign({}, this.filter,  { page: this.currentPage }));
    },
    watch: {
        filter: {
            deep: true,
            handler() {
                this.searchEvent(Object.assign({}, this.filter,  { page: 1 }));
            },
        },
    },
    components: {
        EmptyState,
        HldsServerSelect,
    }
}
</script>
