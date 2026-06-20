import Vue from "vue";
import VueRouter from "vue-router";

Vue.use(VueRouter);

import PlayersList from "@/views/players/PlayersList.vue";
import EventsList from "@/views/events/EventsList.vue";
import AdminDashboard from "@/views/admin/AdminDashboard.vue";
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
            component: EventsList,
            meta: { requiresIPCheck: true },
        },
        {
            path: "/admin",
            name: "admin",
            component: AdminDashboard,
            meta: { requiresIPCheck: true },
        },
    ],
});

router.beforeEach(async (to, from, next) => {
    // console.log("ROUTE:", to.fullPath);
    if (to.meta.requiresIPCheck) {
        try {
            const response = await axios.get("/v1/check-ip");
            if (!response.data.allowed) {
                next({
                    name: "players",
                });
                return;
            }
            next();
        } catch (error) {
            // console.error("IP check failed:", error);
            next({ name: "players" });
            return;
        }
    } else {
        next();
    }
});

export default router;
