import adminapi from "@/adminapi";
export default function fetchServersStatuses() {
    return adminapi
        .get(`/v1/system/server-status`)
        .then((response) => response.data.data)
        .catch((error) => {
            console.error("Error fetching players:", error);
            return Promise.reject(error);
        });
}
