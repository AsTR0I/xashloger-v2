import Vue from "vue";
import Vuex from "vuex";

import players from "./players";
import events from "./events";

Vue.use(Vuex);

export default new Vuex.Store({
    // `strict mode` не должен использоваться в `production`!
    strict: true,

    modules: {
        players,
        events,
    },
});
