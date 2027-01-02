;(router=>{try{
// The menu of the browser (Back, Refresh, Print) is only useful where text can be copied or pasted.
addEventListener("contextmenu",e=>{if(!e.target.closest?.("input,textarea,[contenteditable]")&&!String(getSelection()))e.preventDefault()});
if(matchMedia("(prefers-reduced-motion: reduce)").matches)return;
if(location.hash.startsWith("#/overlay")){
// The panel opens in another way each time and closes in the same way. The observer runs before the next frame.
const ways=["wave","slit","moon","slide"],html=document.documentElement,tops=new Map;let open=null,closing=null;
// Once in about 500 times a tarot card turns over and breaks into the colors of another theme, which stays.
let rare=null;
const showRare=()=>{const next=P3R.random(),layer=document.createElement("div");
html.dataset.p3Open="rare";layer.className="p3-rare";layer.inert=true;layer.dataset.p3Theme=next.id;
layer.innerHTML=`<i class="rays"></i><i class="flash"></i><div class="card"><div class="back"></div><div class="front"><svg viewBox="0 0 120 200"><path d="M8 8H112V192H8z" fill="none" stroke="currentColor" stroke-width="2"/><g fill="currentColor"><path d="M60 42L68 78 104 86 68 94 60 130 52 94 16 86 52 78z"/><circle cx="60" cy="24" r="5"/><circle cx="24" cy="176" r="4"/><circle cx="96" cy="176" r="4"/></g></svg><b>${next.short}</b></div></div><b class="name">${next.name}</b>`;
document.body.append(layer);
const change=setTimeout(()=>P3R.set(next.id),1000),end=()=>{clearTimeout(change);clearTimeout(stop);P3R.set(next.id);layer.remove();rare=null;if(html.dataset.p3Open==="rare")html.dataset.p3Open="moon"},stop=setTimeout(end,2300);
return{end}};
document.addEventListener("scroll",e=>tops.set(e.target,e.target.scrollTop),true);
new MutationObserver(changes=>{const now=document.querySelector(".ov:not(.p3-close) .veil");
if(now===open)return;
closing?.remove();closing=null;
rare?.end();
if(now&&Math.random()<1/500)rare=showRare();
else if(now){const other=ways.filter(way=>way!==html.dataset.p3Open);html.dataset.p3Open=other[Math.random()*other.length|0]}
else{
// The tracker is done with the old panel, so it fades out in a layer that takes no clicks.
const from=changes.find(change=>[...change.removedNodes].includes(open))?.target;
if(from?.isConnected&&from.matches(".ov")){const layer=closing=from.cloneNode(false);layer.classList.add("p3-close");layer.inert=true;layer.append(open);document.body.append(layer);
tops.forEach((top,el)=>{if(open.contains(el))el.scrollTop=top});setTimeout(()=>layer.remove(),240)}}
tops.clear();open=now}).observe(document.body,{childList:true,subtree:true});
return}
const add=(cls,html)=>{const el=document.createElement("div");el.className=cls;el.innerHTML=html;document.body.append(el);return el};
const ticks=Array.from({length:12},(_,i)=>`<path d="M448 ${i%3?72:70}V${i%3?78:82}" stroke="#12389c" stroke-width="${i%3?2:3.5}" transform="rotate(${i*30} 448 132)"/>`).join("");
const splash=add("p3-splash",`<svg viewBox="0 0 600 330"><defs>
<linearGradient id="p3a" x2="1"><stop stop-color="#030d33"/><stop offset=".55" stop-color="#0c2fa0"/><stop offset="1" stop-color="#1a5cff"/></linearGradient>
<linearGradient id="p3b" x2="1" y2="1"><stop stop-color="#fff"/><stop offset="1" stop-color="#a9e2ff"/></linearGradient>
<radialGradient id="p3c"><stop offset=".5" stop-color="#45b4ff" stop-opacity=".7"/><stop offset="1" stop-color="#1a5cff" stop-opacity="0"/></radialGradient></defs>
<g class="bar"><path d="M352 46L556 11l-3 9L349 55z" fill="#1a5cff"/><path d="M444 20L556 1l-1 4L443 24z" fill="#fff"/><path d="M45 312L292 270l-3 9L42 321z" fill="#45d9ff"/></g>
<g class="panel"><path d="M-60 0H680V330H-60z" fill="url(#p3a)"/>
<g class="drift" fill="#2f7dff" opacity=".3"><path d="M190 130L560 67l-12 34L178 164z"/><path d="M60 205L330 159l-9 26L51 231z"/><path d="M270 235L620 175l-6 16L264 251z" fill="#45d9ff"/></g>
<g class="moon"><circle cx="448" cy="132" r="125" fill="url(#p3c)"/><circle cx="448" cy="132" r="69" fill="url(#p3b)"/>
<g fill="#7cc4f5" opacity=".6"><circle cx="414" cy="110" r="11"/><circle cx="477" cy="162" r="14"/><circle cx="430" cy="168" r="7"/><circle cx="486" cy="108" r="6"/></g>${ticks}
<path class="hour" d="M445 132L446 98h4l1 34z" fill="#081b57"/><path class="min" d="M446 132L447 80h2l1 52z" fill="#081b57"/><circle cx="448" cy="132" r="5" fill="#1a5cff"/></g>
<g fill="none" stroke="#dff6ff" stroke-width="1.5"><circle class="ring" cx="448" cy="132" r="72"/><circle class="ring" cx="448" cy="132" r="72"/></g>
<g transform="translate(72 196) rotate(-9.6) skewX(-12)"><text font-size="30" fill="#bdf3ff" letter-spacing="2">SHINRI</text><text class="big" y="50" font-size="53" fill="#fff" stroke="#1a5cff" stroke-width="7" paint-order="stroke">TRACKER</text></g>
<path class="flash" d="M-60 0H680V330H-60z" fill="#dff6ff"/></g></svg>`);
const end=()=>{splash.remove();removeEventListener("keydown",end)};
splash.onclick=end;addEventListener("keydown",end);setTimeout(end,2750);
if(!document.startViewTransition)return;
let seed=7;const rnd=()=>(seed=seed*16807%2147483647)/2147483647;
const bubbles=Array.from({length:46},()=>`<circle cx="${250+rnd()*500|0}" cy="${rnd()*750|0}" r="${2+rnd()*9|0}"/>`).join("");
const wave=(x,c,w,b)=>`<path d="M${x+90} -20C${x-60} 150 ${x+130} 260 ${x+20} 400S${x-20} 600 ${x-110} 780" stroke="${c}" stroke-width="${w}" filter="url(#p3${b})"/>`;
add("p3-band",`<svg viewBox="0 0 1000 750" preserveAspectRatio="xMidYMid slice"><defs><filter id="p3f" x="-100%" width="300%"><feGaussianBlur stdDeviation="22"/></filter><filter id="p3g" x="-100%" width="300%"><feGaussianBlur stdDeviation="6"/></filter></defs>
<path d="M0 0H1000V750H0z" fill="#2440d8"/><g fill="none">${wave(380,"#7a5ce0",90,"f")}${wave(470,"#1fb4ff",90,"f")}${wave(480,"#a8fbff",26,"g")}${wave(620,"#1a2fb8",70,"f")}${wave(690,"#45d9ff",60,"f")}${wave(700,"#c6ffff",14,"g")}<g stroke="#fff" stroke-width="2" opacity=".85">${bubbles}</g></g></svg><i></i><i></i><i></i><i></i>`);
const root=document.documentElement;let done=()=>{},run=0;
router.afterEach(()=>done());
router.beforeResolve((to,from)=>{
if(!from.matched.length||to.path===from.path||document.hidden||splash.isConnected||!document.querySelector(".shell>.main"))return;
return new Promise(go=>{
const id=++run;root.classList.remove("p3-on");root.classList.add("p3-vt");
const t=document.startViewTransition(()=>new Promise(ok=>{root.classList.add("p3-on");done=()=>setTimeout(ok,30);setTimeout(ok,500);go()}));
t.ready.catch(()=>{});t.updateCallbackDone.catch(()=>go());
t.finished.catch(()=>{}).then(()=>{id===run&&root.classList.remove("p3-vt","p3-on")})})});
}catch(e){console.warn("p3r",e)}})(ROUTER);
