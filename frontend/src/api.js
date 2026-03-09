//capa de datos conoce el backend

//url
const url = "http://localhost:8080/canciones"
//lave API
const API_KEY = "tyler_secret_2026"

export async function obtenerCancionId(id){
    try{
        const response = await fetch(`${url}/${id}`,{
            method: "GET",
            headers: {"Content-Type": "application/json",}
        });
        
        if (!response.ok){
            throw new Error(`El servidor respondio con codigo: ${response.status}`);
        }

        const data = await response.json()
        return data;
        
    }catch(error){
        console.error("Error en la petición", error.message)
        return null
    }
}

export async function crearCancion(datosCancion){
    try{
        const response = await fetch(url,{
            method: "POST",
            headers: {
                "Content-Type": "application/json",
                 "X-API-KEY": API_KEY
            },
            body: JSON.stringify(datosCancion)
        });

        if (!response.ok){
            const errorData = await response.json().catch(() => ({}))
            throw new Error(errorData.error || `Error ${response.status}`);
        }

        const data = await response.json()
        return data;

    }catch(error){
        console.error("Error en la peticón",error.message);
        throw error;
    }
}

export async function eliminarCancion(id){
    try{
        const response = await fetch(`${url}/${id}`,{
            method: "DELETE",
            headers: {
                "Content-Type": "application/json",
                 "X-API-KEY": API_KEY
            },
        });

        if (!response.ok){
           throw new Error(`El servidor respondio con codigo: ${response.status}`);
        }

        return true;

    }catch(error){
        console.error("Error en la peticón",error.message);
        return false
    }
}

export async function obtenerCanciones(limit = 12, offset =0){
    try{
        const response = await fetch(`${url}?limit=${limit}&offset=${offset}`,{
            method: "GET",
            headers: {"Content-Type":"application/json"},
        });

        if (!response.ok){
            throw new Error(`El servidor respondio con codigo: ${response.status}`);
        }

        const data = await response.json()
        return data;

    }catch(error){
        console.error("Error en la petición", error.message);
        return []
    }
}

export async function editarCancion(id,cancionEditada){
    try{
        const response = await fetch(`${url}/${id}`,{
            method: "PUT",
            headers: {
                "Content-Type": "application/json",
                 "X-API-KEY": API_KEY
            },
            body: JSON.stringify(cancionEditada)
        });

        if (!response.ok){
            const errorData = await response.json().catch(() => ({}))
            throw new Error(errorData.error || `Error ${response.status}`);
        }

        return await response.json();

    }catch(error){
        console.error("Error en la petición", error.message);
        return null
    }
}
