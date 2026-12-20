class ProofPlate extends HTMLElement {
  constructor() {
    super();
    const root = this.attachShadow({mode:"open"});
    const group = document.createElement("fieldset");
    const legend = document.createElement("legend");
    legend.id="name";
    const label = document.createElement("label");
    label.textContent="Quality ";
    const quality = document.createElement("select");
    quality.id = "quality";
    quality.replaceChildren(new Option("Rough","rough"),new Option("Fine","fine"));
    label.append(quality);
    const button=document.createElement("button");
    button.type="button";button.id="show";button.textContent="Preview";
    button.addEventListener("click",()=>{
      button.dispatchEvent(new CustomEvent("proof-preview",{
        bubbles:true,composed:false,detail:{id:this.dataset.id,quality:quality.value}
      }));
    });
    group.append(legend,label,button);root.append(group);
  }
  connectedCallback() {
    this.shadowRoot.querySelector("#name").textContent=this.dataset.label;
  }
}
customElements.define("proof-plate",ProofPlate);

const rack=document.querySelector("#rack"), result=document.querySelector("#sample-text");
let serial=0;
rack.addEventListener("proof-preview",async event=>{
  const {id,quality}=event.detail;
  const mine=++serial;
  const path="/api/plates/"+encodeURIComponent(id)+"?"+new URLSearchParams({quality});
  const response=await fetch(path);
  if (!response.ok) return;
  const preview=await response.json();
  if (mine===serial) result.value=preview.caption;
});
fetch("/api/plates").then(r=>r.json()).then(({plates})=>{
  rack.replaceChildren(...plates.map(({id,label})=>{
    const item=document.createElement("proof-plate");
    item.dataset.id=id;item.dataset.label=label;return item;
  }));
});
