;(()=>{
// The page may only load pictures from the helper program, so the width of a picture tells its state.
const url="http://localhost:P3R_LINK/",version="P3R_VERSION";
if(location.hash.startsWith("#/overlay"))return;
const words={
ru:["Тема P3R "+version,"Проверить обновления","Проверяю…","Новых версий нет","Тема обновлена","Перезапустить трекер","Не удалось проверить","Ещё раз","Перезапускаю…"],
en:["P3R theme "+version,"Check for updates","Checking…","No new version","Theme updated","Restart the tracker","Could not check","Try again","Restarting…"]};
const IDLE=1,CHECKING=2,LATEST=3,RESTART=4,FAILED=5;
const view={[IDLE]:[0,1],[CHECKING]:[0,2],[LATEST]:[3,1],[RESTART]:[4,5],[FAILED]:[6,7]};
const box=document.createElement("div"),label=document.createElement("span"),button=document.createElement("button");
box.className="p3-update";box.append(label,button);
let state=0,busyUntil=0,restarting=false;
const ask=command=>new Promise(done=>{const picture=new Image;picture.onload=()=>done(picture.naturalWidth);picture.onerror=()=>done(0);picture.src=url+command+"?theme="+(document.documentElement.dataset.p3Theme||"")+"&"+Date.now()});
const draw=()=>{
const text=words[document.documentElement.lang==="en"?"en":"ru"],[first,second]=view[state]||view[IDLE];
label.textContent=text[first];button.textContent=text[restarting?8:second];
button.disabled=restarting||state===CHECKING;box.dataset.state=state;box.hidden=!state;
if(!box.isConnected)document.querySelector(".shell .side-foot")?.before(box)};
const refresh=async command=>{
const next=await ask(command);
// The helper restarts while it updates itself.
if(next||Date.now()>busyUntil)state=next;
draw()};
button.onclick=()=>{
if(state===RESTART){restarting=true;setTimeout(()=>{restarting=false;draw()},15e3);refresh("restart")}
else{busyUntil=Date.now()+9e4;state=CHECKING;draw();refresh("check")}};
let ticks=0;
setInterval(()=>{if(document.hidden)return;if(state===CHECKING||ticks++%5===0)refresh("status");else draw()},1e3);
refresh("status");
// The helper tells Discord the theme, which may also change while the window is hidden.
new MutationObserver(()=>ask("status")).observe(document.documentElement,{attributeFilter:["data-p3-theme"]})})();
