"use strict";
const $=x=>document.querySelector(x);
const el=(tag,text,cls="")=>{const n=document.createElement(tag);n.textContent=text;n.className=cls;return n};
const modal=$("dialog");
let key="",state,selected="",busy=false;
function disconnect(){
 key="";state=null;$("#console").hidden=true;$("#login").hidden=false;$("#mode").textContent="Disconnected";modal.close()
}
async function call(path,body){
 let res;
 try{res=await fetch(path,{redirect:"error",method:body?"POST":"GET",headers:{Authorization:"Bearer "+key,"Content-Type":"application/json"},body:body&&JSON.stringify(body)})}catch(e){disconnect();throw e}
 if(res.status===401)disconnect();
 if(!res.ok)throw Error(({401:"Access denied",409:"State changed. Refresh and retry.",400:"Invalid workload",422:"Quota exceeded"})[res.status]||"Request failed "+res.status);
 return res.text()
}
function act(fn){return async()=>{try{await fn()}catch(e){$(modal.open?"#issue":"#error").textContent=e.message}}}
function button(title,fn){const n=el("button",title);n.onclick=act(fn);return n}
async function change(body){await call("/v1",body);modal.close();await refresh()}
function show(title,text,spec){
 $("#title").textContent=title;$("#output").textContent=text;$("#issue").textContent="";
 $("#apply").hidden=$("#spec").hidden=!spec;
 if(!modal.open)modal.showModal()
}
function edit(a){
 const spec=a?.Spec||{Version:"v1",Name:"atlas",Image:state.Image,Command:"serve",Args:"blue",Region:"west",Port:8080,Request:{CPU:100,Memory:32},Limit:{CPU:250,Memory:64},Replicas:2,Spread:true};
 $("#spec").value=JSON.stringify(spec,null,2);
 $("#apply").onclick=act(async()=>{const input=JSON.parse($("#spec").value);if(a&&!confirm("Replace desired specification?"))return;await change({Action:"apply",Spec:input,Generation:a?.Generation||0})});
 show("Deploy workload","Edit the v1 specification",true)
}
function render(){
 $("#mode").textContent=state.Simulator?"SIMULATOR":"DOCKER  /  LOCAL";
 $("#capacity").replaceChildren(...state.Bins.map(({Used,Cap},i)=>{
 const box=el("article","");box.append(el("h2","Worker 0"+(i+1)));
 for(const [name,unit] of [["CPU","mCPU"],["Memory","MiB"]]){
 const p=el("progress","");p.max=Cap[name];p.value=Used[name];p.setAttribute("aria-label",name+" reserved");
 box.append(el("small",Used[name]+" / "+Cap[name]+" "+unit),p)}
 return box
 }));
 const apps=Object.values(state.Apps);
 $("#list").replaceChildren(el("h2",apps.length?"Service inventory":"No workloads deployed"));
 for(const a of apps){
 const {Name,Replicas}=a.Spec, ready=(a.Replicas||[]).filter(r=>r.Phase==="Healthy").length;
 const row=el("div","","line item"),actions=el("div","","actions"),label=el("div","");
 label.append(el("strong",Name),el("b","Revision "+a.Revision+" · g"+a.Generation));
 const send=(Action,extra={})=>change({Action,Name,Generation:a.Generation,...extra});
 actions.append(button("Inspect",()=>{selected=Name;render();show(Name,JSON.stringify({spec:a.Spec,history:a.History},null,2))}),
 button("Logs",async()=>show("Startup logs",await call("/logs/"+Name)||"No logs yet")),
 button("Edit",()=>edit(a)),button("Scale down",()=>Replicas>0&&confirm("Reduce replicas?")&&send("scale",{Count:Replicas-1})),
 button("Scale up",()=>send("scale",{Count:Replicas+1})),
 button("Roll back",()=>confirm("Restore previous specification?")&&send("rollback")),button("Remove",()=>confirm("Remove "+Name+"?")&&send("delete")));
 row.append(label,el("em",a.Phase,a.Phase==="Ready"?"ok":""),el("strong",ready+" / "+Replicas),actions);
 $("#list").append(row)
 }
 const a=state.Apps[selected]||apps[0],box=$("#replicas");box.replaceChildren();
 if(a){
 box.append(el("b",a.Spec.Name+" · "+a.Spec.Args),el("small",(a.Reason||"Awaiting placement")+" · "+a.Failures+" failures"));
 for(const r of a.Replicas||[]){
 const line=el("div","","item");line.append(el("b","Worker 0"+r.Worker+"  /  "+r.Phase+"  ·  r"+r.Revision),el("small",r.ID.slice(0,12)+"   "+(r.Bytes?(r.Bytes/1048576).toFixed(1)+" MiB observed":"No memory sample")));
 box.append(line)
 }}
 $("#events").replaceChildren(...(state.Events||[]).slice().reverse().map(e=>{
 const line=el("div","","item");line.append(el("time",new Date(e.Time).toLocaleTimeString()),e.Name+" · "+e.Message.replace(/ks-[a-f0-9]{32}-/g,"replica "));return line
 }))
}
async function refresh(){
 if(busy)return;busy=true;
 try{state=JSON.parse(await call("/v1"));$("#login").hidden=true;$("#console").hidden=false;$("#error").textContent="";
 if(!$("#list").contains(document.activeElement)||document.activeElement.tagName!=="BUTTON")render();
 else if(!modal.open){const active=document.activeElement;const i=[...$("#list").querySelectorAll("button")].indexOf(active);render();$("#list").querySelectorAll("button")[i]?.focus({preventScroll:true})}
 }finally{busy=false}
}
$("#login").onsubmit=e=>{e.preventDefault();key=$("#key").value;$("#key").value="";act(refresh)()};
$("#new").onclick=()=>edit();$("#close").onclick=()=>modal.close();
setInterval(()=>{if(state&&!modal.open)act(refresh)()},1500);
