import {chromium} from "playwright";
import {readFileSync} from "node:fs";
import assert from "node:assert/strict";
const browser=await chromium.launch();
try {
 for(const width of [1360,390]){
  const p=await browser.newPage({viewport:{width,height:900}});
  p.setDefaultTimeout(18000);
  const errors=[];p.on("pageerror", e=>errors.push(e.message));
  await p.goto("http://127.0.0.1:8787");
  const click=label=>p.getByRole("button",{name:label,exact:true}).click();
  const wait=text=>p.getByText(text,{exact:true}).first().waitFor();
  await p.fill("#key","invalid");await click("Connect");await wait("Access denied");
  await p.fill("#key",readFileSync(process.env.KS_HOME+"/token","utf8"));await click("Connect");
  await wait("No workloads deployed");
  await click("New workload");await click("Deploy");await wait("2 / 2");
  await click("Inspect");await wait("atlas");await click("Close");await click("Logs");await p.locator("#output").filter({hasText:/started|simulated/}).waitFor();
  await click("Close");
  await p.screenshot({path:"reports/"+(process.env.KS_IMAGE?"docker":"console")+"-"+width+".png",fullPage:true});
  assert(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
  p.on("dialog",d=>d.accept());
  await click("Scale up");await wait("3 / 3");
  await click("Roll back");await wait("2 / 2");
  await click("Remove");await wait("No workloads deployed");
  assert.deepEqual(errors,[]);await p.close();console.log("PASS",width)
 }
}finally{await browser.close()}
