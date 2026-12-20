for(const panel of document.querySelectorAll("[data-desk]")){
  const url="/api/desk/"+panel.dataset.desk;
  const input=document.querySelector("[data-desk] input"), saved=panel.querySelector("output");
  async function get(options) {
    const response=await fetch(url,options);if(!response.ok)return;
    const value=(await response.json()).value;
    saved.value=String(value);input.value=String(value);
  }
  const act=body=>get({method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(body)});
  panel.querySelector("[data-set]").addEventListener("click",()=>act({set:Number(input.value)}));
  panel.querySelector("[data-reset]").addEventListener("click",()=>act({reset:true}));
  get();
}
