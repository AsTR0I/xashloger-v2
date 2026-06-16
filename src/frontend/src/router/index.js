import Vue from "vue";
import VueRouter from "vue-router";

Vue.use(VueRouter);

import PlayersList from "../views/players/PlayersList.vue";

const router = new VueRouter({
    mode: "history",
    base: "/",
    // base: import.meta.env.BASE_URL,
    routes: [
        {
            // tenants
            path: "/:page(\\d+)?",
            name: "players",
            props: (route) => ({ page: Number(route.params.page) || 1 }),
            component: PlayersList,
        },
        {
            // events
            path: "/events/:page(\\d+)?",
            name: "events",
            props: (route) => ({ page: Number(route.params.page) || 1 }),
            component: PlayersList,
        },
    ],
});

router.beforeEach((to, from, next) => {
    console.log("ROUTE:", to.fullPath);
    next();
});

export default router;
