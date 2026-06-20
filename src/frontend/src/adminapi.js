import axios from "axios";
import router from "./router";

const adminapi = axios.create({
    baseURL: import.meta.env.VITE_ADMIN_API_URL,
    headers: {
        "Content-Type": "application/json",
    },
});

adminapi.interceptors.response.use(
    (response) => {
        return response;
    },
    (error) => {
        if (error.response && error.response.status === 403) {
            router.push("/");
        }
        return Promise.reject(error);
    },
);
export default adminapi;
