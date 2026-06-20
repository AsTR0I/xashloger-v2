<template>
    <v-app id="app">
        <v-app-bar app dark color="primary">
            <!-- <v-app-bar-nav-icon @click.stop="drawer = !drawer" /> -->

            <v-toolbar-title>
                <router-link
                    class="white--text"
                    style="text-decoration: none"
                    :to="{ name: 'players' }"
                >
                    XashLoggerPsycho
                </router-link>
            </v-toolbar-title>

            <v-spacer />

            <v-toolbar-items class="hidden-sm-and-down">
                <template v-for="(item, i) in items">
                    <v-btn
                        :key="i"
                        v-if="!item.children"
                        text
                        :to="item.route"
                        exact
                    >
                        <v-icon left v-if="item.icon">
                            {{ item.icon }}
                        </v-icon>

                        {{ item.title }}
                    </v-btn>

                    <!-- dropdown -->
                    <v-menu v-else offset-y>
                        <template v-slot:activator="{ on, attrs }">
                            <v-btn text v-bind="attrs" v-on="on">
                                {{ item.title }}
                                <v-icon right>mdi-chevron-down</v-icon>
                            </v-btn>
                        </template>

                        <v-list>
                            <v-list-item
                                v-for="(child, j) in item.children"
                                :key="j"
                                :to="child.route"
                            >
                                <v-list-item-title>
                                    {{ child.title }}
                                </v-list-item-title>
                            </v-list-item>
                        </v-list>
                    </v-menu>
                </template>
            </v-toolbar-items>
        </v-app-bar>

        <v-main>
            <v-container fluid>
                <v-slide-x-reverse-transition hide-on-leave>
                    <router-view />
                </v-slide-x-reverse-transition>
            </v-container>
        </v-main>
    </v-app>
</template>

<script>

export default {
  name: "App",

  data() {
    return {
        drawer: null,
        items: [
        {
        //   icon: "",
          title: "Players",
          route: { name: "players" },
        },
        {
          //   icon: "",
          title: "Events",
          route: { name: "events" },
        },
        {
            title:"Admin",
            route: {name: "admin"}
        }
    ],
        csrfToken:
            document
                .querySelector('meta[name="csrf-token"]')
                ?.getAttribute("content") || "",
    }
  }
}
</script>
