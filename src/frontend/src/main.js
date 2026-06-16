/**
 * First we will load all of this project's JavaScript dependencies which
 * includes Vue and other libraries. It is a great starting point when
 * building robust, powerful web applications using Vue and Laravel.
 */

import Vue from "vue";
import axios from "axios";
import router from "./router";
import store from "./store";
import _ from "lodash";

// Vuetify
import Vuetify from "vuetify";
import en from "vuetify/es5/locale/en";
import "./assets/app.css";
import "./assets/checkbox.css";
import "vuetify/dist/vuetify.min.css";

Vue.use(Vuetify);

window.Vue = Vue;
window._ = _;
window.axios = axios;
window.axios.defaults.headers.common["X-Requested-With"] = "XMLHttpRequest";

import AppComponent from "./App.vue";
Vue.component("app-component", AppComponent);

new Vue({
    router,
    store,
    vuetify: new Vuetify({
        lang: {
            locales: { en },
            current: "en",
        },
        icons: {
            iconfont: "md",
        },
        theme: {
            themes: {
                light: {
                    primary: "#1976D2",
                    secondary: "#424242",
                    accent: "#82B1FF",
                    error: "#FF5252",
                    info: "#2196F3",
                    success: "#4CAF50",
                    warning: "#FFC107",
                },
            },
        },
    }),
    render: (h) => h(AppComponent),
}).$mount("#app");
