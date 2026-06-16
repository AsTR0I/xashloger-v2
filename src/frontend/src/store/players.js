export default {
    namespaced: true,

    state: {
        filter: {
            search: null,
        },
        currentPage: 1,
        period: null,
    },

    mutations: {
        updateFilterSearch(state, search) {
            state.filter.search = search;
        },
        updateCurrentPage(state, page) {
            state.currentPage = page;
        },
        updatePeriod(state, period) {
            state.period = period;
            state.currentPage = 1;
        },
    },
};
