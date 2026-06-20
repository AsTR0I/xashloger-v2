export default {
    namespaced: true,

    state: {
        filter: {
            search: null,
            type: null,
            server: null,
        },
        currentPage: 1,
    },

    mutations: {
        updateCurrentPage(state, page) {
            state.currentPage = page;
        },
        updateFilterType(state, type) {
            state.filter.type = type;
        },
        updateFilterSearch(state, search) {
            state.filter.search = search;
        },
        updateFilterServer(state, server) {
            state.filter.server = server;
        },
    },
};
