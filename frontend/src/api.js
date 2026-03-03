//capa de datos
async function getPosts(){
    try{
        const response = await fetch("http://localhost:8080/canciones")
        const data = await response.json()

        console.log(data)
    }catch(error){
        console.log("Error", error)
    }
}