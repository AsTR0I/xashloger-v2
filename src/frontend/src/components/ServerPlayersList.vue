<template>
    <v-card :loading="loading">
        <v-card-title>
            <div class="row no-gutters align-center">
                <div class="col">Players Online</div>

                <div class="col-auto">
                    <v-btn icon title="Обновить" @click="refresh">
                        <v-icon>refresh</v-icon>
                    </v-btn>
                </div>
            </div>
        </v-card-title>

        <v-card-text>
            <v-expansion-panels accordion>
                <v-expansion-panel v-for="server in servers" :key="server.addr">
                    <v-expansion-panel-header>
                        {{ server.addr }}
                        - ({{ server.players?.length || 0 }}/16) players
                    </v-expansion-panel-header>

                    <v-expansion-panel-content>
                        <v-list dense>
                            <v-list-item
                                v-for="player in server.players"
                                :key="player.name"
                            >
                                <div class="d-flex align-center w-100">
                                    <span class="mr-4">
                                        {{ player.name }}
                                    </span>

                                    <span class="mr-4">
                                        {{ player.frags }}
                                    </span>

                                    <span>
                                        {{ player.addr }}
                                    </span>

                                    <v-spacer />

                                    <v-btn small text disabled class="mr-2">
                                        kick
                                    </v-btn>

                                    <v-btn small text disabled> track </v-btn>
                                </div>
                            </v-list-item>

                            <v-list-item v-if="!server.players?.length">
                                <v-list-item-content>
                                    No players online
                                </v-list-item-content>
                            </v-list-item>
                        </v-list>
                    </v-expansion-panel-content>
                </v-expansion-panel>
            </v-expansion-panels>
        </v-card-text>
    </v-card>
</template>

<script>
export default {
    name: 'ServerPlayersList',
    props: {
        servers: {
            type: Array,
            default: () => []
        },
        loading: Boolean
    },
    methods: {
        refresh() {
        this.$emit('refresh')
        }
    },
}
</script>
