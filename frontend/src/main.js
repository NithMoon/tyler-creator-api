import {obtenerCanciones,obtenerCancionId,crearCancion,eliminarCancion,editarCancion} from './api.js'

const btnCargarCanciones = document.getElementById("btn-cargar")
const btnNuevaCancion = document.getElementById("btn-nuevo")
const modalFormulario = document.getElementById("modal-form")
const cerrarFormulario = document.getElementById("btn-cerrar-form")
const formulario = document.getElementById("form-cancion")

btnCargarCanciones.addEventListener("click",async()=>{
    try{
        const lista = await obtenerCanciones(10,0)
        renderizarCanciones(lista)

    }catch(error){
        console.error("Error al imprimir datos", error.message);
    }
});

btnNuevaCancion.addEventListener("click",()=>{modalFormulario.showModal()});

cerrarFormulario.addEventListener("click",()=>{modalFormulario.close()});

formulario.addEventListener("submit", async (e) => {
    e.preventDefault();
    const formDatos = new FormData(formulario);
    const idExistente = document.getElementById("input-id").value;

    // Procesamos artistas 
    const artistasTexto = formDatos.get('artistas') || ""; 
    const artistasLimpios = artistasTexto.split(',').map(n => n.trim()).filter(n => n !== "");
    
    const datosCancion = {
        titulo: formDatos.get('titulo'),
        album_id: parseInt(formDatos.get('album')),
        duracion_segundos: parseInt(formDatos.get('duracion')),
        artistas_invitados: artistasLimpios
    };

    try {
        let respuesta;
        if (idExistente) {
            // EDITAR
            respuesta = await editarCancion(idExistente, datosCancion);
            // Actualizamos el objeto en nuestra lista local
            const index = listadoCanciones.findIndex(c => c.id == idExistente);
            listadoCanciones[index] = respuesta;
        } else {
            // CREAR
            respuesta = await crearCancion(datosCancion);
            listadoCanciones.push(respuesta);
        }

        if (respuesta) {
            renderizarCanciones(listadoCanciones);
            modalFormulario.close();
            formulario.reset();
            document.getElementById("input-id").value = ""; // Limpiamos el ID oculto
        }
    } catch (error) {
        alert("Hubo un problema: " + error.message);
    }
});

// Este es nuestro "almacén" local (Estado)
let listadoCanciones = [];

function renderizarCanciones(canciones) {
    const listaUL = document.getElementById('lista-canciones');
    
    // Guardamos una copia en nuestro objeto local para usarla después
    listadoCanciones = canciones;

    if (canciones.length === 0) {
        listaUL.innerHTML = `<p class="text-center text-sky-400 italic">No se encontraron canciones.</p>`;
        return;
    }

    // 🔄 El "Mapa": Transformamos datos en HTML
    const htmlString = canciones.map(cancion => {
        return `
            <li class="flex items-center justify-between bg-white/5 p-4 rounded-lg border border-white/10 hover:border-sky-500 transition-all group">
                <div class="flex flex-col">
                    <span class="text-xs font-bold text-pink-500 uppercase tracking-widest">ID: ${cancion.id}</span>
                    <h3 class="text-lg font-bold text-white group-hover:text-green-400 transition-colors">${cancion.titulo}</h3>
                    <p class="text-sm text-sky-300">Álbum: ${cancion.album_id} • ${cancion.duracion_segundos}s</p>
                </div>

                <div class="flex gap-2">
                    <button 
                        data-id="${cancion.id}" 
                        class="btn-editar bg-sky-700/50 hover:bg-sky-600 text-white px-3 py-1.5 rounded text-xs font-bold transition-colors">
                        EDITAR
                    </button>
                    <button 
                        data-id="${cancion.id}" 
                        data-titulo="${cancion.titulo}"
                        class="btn-eliminar bg-pink-900/50 hover:bg-pink-700 text-white px-3 py-1.5 rounded text-xs font-bold transition-colors">
                        BORRAR
                    </button>
                </div>
            </li>
        `;
    }).join(''); // El .join('') convierte el array de strings en un solo texto gigante

    // 💉 Inyección al DOM
    listaUL.innerHTML = htmlString;
}

const modalEliminar = document.getElementById("modal-eliminar");
const textoEliminar = document.getElementById("texto-eliminar");
const btnConfirmarEliminar = document.getElementById("btn-confirmar-eliminar");
const btnCerrarEliminar = document.getElementById("btn-cerrar-eliminar");

let idSeleccionado = null;


document.getElementById('lista-canciones').addEventListener("click",(e)=>{
    const btnBorrar = e.target.closest(".btn-eliminar");
    if(btnBorrar){
        idSeleccionado = btnBorrar.dataset.id;
        const titulo = btnBorrar.dataset.titulo;

        textoEliminar.innerText = titulo;
        modalEliminar.showModal();
    }

    const btnEditar = e.target.closest(".btn-editar");
    if(btnEditar){
        idSeleccionado = btnEditar.dataset.id;
        prepararEdicion(idSeleccionado);
    }
});

btnConfirmarEliminar.addEventListener("click", async () => {
    if (!idSeleccionado) return;

    const exito = await eliminarCancion(idSeleccionado);
    if (exito) {
        // Actualizamos nuestro "almacén" local quitando la borrada
        listadoCanciones = listadoCanciones.filter(c => c.id != idSeleccionado);
        renderizarCanciones(listadoCanciones);
        
        modalEliminar.close();
        idSeleccionado = null;
    }
});

btnCerrarEliminar.addEventListener("click", () => modalEliminar.close());

function prepararEdicion(id) {
    const cancion = listadoCanciones.find(c => c.id == id);
    
    if (cancion) {
        // Llenamos los inputs 
        document.getElementById("input-id").value = cancion.id;
        document.getElementById("input-titulo").value = cancion.titulo;
        document.getElementById("input-album").value = cancion.album_id;
        document.getElementById("input-duracion").value = cancion.duracion_segundos;
        // Convertimos el array de Go ["A", "B"] a texto "A, B" para el input
        document.getElementById("input-artistas").value = cancion.artistas_invitados.join(", ");
        
        // Cambiamos el estilo visual para indicar edición
        document.getElementById("modal-titulo").innerText = "Editar Canción";
        document.getElementById("modal-titulo").classList.replace("text-green-400", "text-sky-400");
        
        modalFormulario.showModal();
    }
}

btnNuevaCancion.addEventListener("click", () => {
    formulario.reset();
    document.getElementById("input-id").value = ""; // ¡Vital!
    document.getElementById("modal-titulo").innerText = "Nueva Canción";
    document.getElementById("modal-titulo").classList.replace("text-sky-400", "text-green-400");
    modalFormulario.showModal();
});
