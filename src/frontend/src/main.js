/**
 * First we will load all of this project's JavaScript dependencies which
 * includes Vue and other libraries. It is a great starting point when
 * building robust, powerful web applications using Vue and Laravel.
 */

import Vue from "vue";
import router from "./router";
import store from "./store";
import _ from "lodash";
import api from "./api";
import adminapi from "./adminapi";
// Vuetify
import Vuetify from "vuetify";
import en from "vuetify/es5/locale/en";
import "./assets/app.css";
import "./assets/checkbox.css";
import "vuetify/dist/vuetify.min.css";

// Moment JS
import moment from "moment";

Vue.use(Vuetify);

window.Vue = Vue;
window._ = _;
window.axios = api;
window.adminapi = adminapi;

moment.locale("ru");
window.moment = moment;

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
