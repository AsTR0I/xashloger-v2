import adminapi from "@/adminapi";

export function fetchEvents(params) {
    return adminapi
        .get(`/v1/events`, { params })
        .then((response) => response.data)
        .catch((error) => {
            console.error("Error fetching players:", error);
            return Promise.reject(error);
        });
}
