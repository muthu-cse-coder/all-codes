var menu = document.querySelector(".menubar");
var sidebar = document.querySelector(".sidebar");

menu.onclick = function(){
    sidebar.classList.toggle("stylemenu");
}