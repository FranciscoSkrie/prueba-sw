function agregarTarea() {
  const input = document.getElementById("tareaInput");
  const texto = input.value;

  if (texto === "") return;

  const lista = document.getElementById("lista");

  const li = document.createElement("li");
  li.textContent = texto;

  const boton = document.createElement("button");
  boton.textContent = "X";
  boton.classList.add("eliminar");

  boton.onclick = function () {
    lista.removeChild(li);
  };

  li.appendChild(boton);
  lista.appendChild(li);

  input.value = "";
}