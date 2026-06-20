import { Line, mixins } from "vue-chartjs";

const { reactiveProp } = mixins;
export default {
    extends: Line,

    props: ["chartData", "options"],
    mixins: [reactiveProp],
    watch: {
        options: {
            handler() {
                this.chartRender();
            },
            deep: true,
        },
    },
    methods: {
        chartRender() {
            this.renderChart(this.chartData, this.options);
        },
    },

    mounted() {
        this.chartRender();
    },
};
