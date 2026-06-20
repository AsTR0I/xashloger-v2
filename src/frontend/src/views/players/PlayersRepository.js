import api from "@/api";
export function fetchPlayers(params) {
    return api
        .get(`/v1/players`, { params })
        .then((response) => response.data)
        .catch((error) => {
            console.error("Error fetching players:", error);
            return Promise.reject(error);
        });
}
