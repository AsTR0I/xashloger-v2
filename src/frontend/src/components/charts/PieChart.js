import { Pie, mixins } from "vue-chartjs";

const { reactiveProp } = mixins;

export default {
    extends: Pie,

    props: ["chartData", "options"],
    mixins: [reactiveProp],
    mounted() {
        console.log("chartData", this.chartData);
        console.log("options", this.options);
        this.renderChart(this.chartData, this.options);
    },
};
