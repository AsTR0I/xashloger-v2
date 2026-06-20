import { fileURLToPath, URL } from "node:url";
import { defineConfig } from "vite";
import vue2 from "@vitejs/plugin-vue2";
import vue2Jsx from "@vitejs/plugin-vue2-jsx";

export default defineConfig({
    plugins: [vue2(), vue2Jsx()],
    base: "/",
    resolve: {
        alias: {
            "@": fileURLToPath(new URL("./src", import.meta.url)),
        },
    },
    server: {
        proxy: {
            api: "http://localhost:8080/api",
        },
    },
    build: {
        outDir: "../internal/transport/http/static/dist",
        emptyOutDir: true,
        target: "es2017",
        minify: "terser",
        terserOptions: {
            compress: {
                drop_console: false,
            },
        },
        rollupOptions: {
            output: {
                manualChunks: {
                    vendor: ["vue", "vue-router", "vuex"],
                    vuetify: ["vuetify"],
                    utils: ["axios", "moment", "query-string"],
                },
            },
        },
    },
    prod: {
        outDir: "../internal/transport/http/static/dist",
        emptyOutDir: true,
        target: "es2017",
        minify: "terser",
        terserOptions: {
            compress: {
                drop_console: false,
            },
        },
        rollupOptions: {
            output: {
                manualChunks: {
                    vendor: ["vue", "vue-router", "vuex"],
                    vuetify: ["vuetify"],
                    utils: ["axios", "moment", "query-string"],
                },
            },
        },
    },
    optimizeDeps: {
        include: [
            "vue",
            "vue-router",
            "vuex",
            "vuetify",
            "axios",
            "moment",
            "query-string",
        ],
        esbuildOptions: {
            target: "es2017",
        },
    },
});
