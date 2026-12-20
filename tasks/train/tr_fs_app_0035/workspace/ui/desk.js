const form=document.querySelector("#slip"), out=document.querySelector("#record");
form.addEventListener("submit",async e=>{
  e.preventDefault();
  const data=new FormData(form);
  const resp=await fetch("/api/slip",{method:"POST",body:new URLSearchParams(data)});
  if(!resp.ok) return;
  const {kind,number,label}=await resp.json();out.value=[kind,number,label].join(":");
});
