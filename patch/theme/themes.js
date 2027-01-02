;const P3R=(()=>{
// The window and the panel in the game share the storage, so both follow a change of the theme.
// The width and the two sides of the card that turns over when the theme changes by chance.
const cards={p3:[.706,`P3R_CARD_p3-front`,`P3R_CARD_p3-back`],p4:[.6,`P3R_CARD_p4-front`,`P3R_CARD_p4-back`],p5:[.5,`P3R_CARD_p5-front`,`P3R_CARD_p5-back`]};
const all=[{id:"p3",name:"Persona 3 Reload",card:cards.p3},{id:"p3p",name:"Persona 3 Portable",card:cards.p3},{id:"p4",name:"Persona 4",card:cards.p4},{id:"p5",name:"Persona 5",card:cards.p5}];
const key="p3r.theme",html=document.documentElement;
const show=id=>{html.dataset.p3Theme=all.some(theme=>theme.id===id)?id:"p3";
document.querySelectorAll(".p3-themes button").forEach(button=>button.setAttribute("aria-pressed",button.dataset.p3Theme===html.dataset.p3Theme))};
const set=id=>{try{localStorage.setItem(key,id)}catch{}show(id)};
let saved;try{saved=localStorage.getItem(key)}catch{}
show(saved);
addEventListener("storage",e=>{if(e.key===key)show(e.newValue)});
if(!location.hash.startsWith("#/overlay")){
const box=document.createElement("div");box.className="p3-themes";
for(const{id,name}of all){const button=document.createElement("button");button.dataset.p3Theme=id;button.title=button.ariaLabel=name;button.onclick=()=>set(id);box.append(button)}
const place=()=>{if(!box.isConnected){document.querySelector(".shell .titlebar .wctl")?.before(box);show(html.dataset.p3Theme)}};
place();setInterval(place,1e3)}
return{set,random:()=>{const other=all.filter(theme=>theme.id!==html.dataset.p3Theme);return other[Math.random()*other.length|0]}}})();
