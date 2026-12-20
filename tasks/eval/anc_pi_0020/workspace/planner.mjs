// Studio production graph. Each item lists prerequisites in editorial order.
export const workflow={
  "issue": {
    "owner": "producer",
    "title": "Open this issue",
    "needs": []
  },
  "sources": {
    "owner": "producer",
    "title": "Receive source files",
    "needs": [
      "issue"
    ]
  },
  "style": {
    "owner": "editing",
    "title": "Review house style",
    "needs": [
      "issue"
    ]
  },
  "audio.1": {
    "owner": "sound team",
    "title": "Room Tone",
    "needs": [
      "sources",
      "style"
    ]
  },
  "audio.2": {
    "owner": "sound team",
    "title": "Line Edit",
    "needs": [
      "audio.1"
    ]
  },
  "audio.3": {
    "owner": "sound team",
    "title": "Mix Review",
    "needs": [
      "audio.2"
    ]
  },
  "audio.4": {
    "owner": "sound team",
    "title": "Captions Check",
    "needs": [
      "audio.3",
      "style"
    ]
  },
  "audio.5": {
    "owner": "sound team",
    "title": "Delivery Master",
    "needs": [
      "audio.4"
    ]
  },
  "photo.1": {
    "owner": "picture desk",
    "title": "Source Contact",
    "needs": [
      "sources",
      "style"
    ]
  },
  "photo.2": {
    "owner": "picture desk",
    "title": "Negative Scan",
    "needs": [
      "photo.1"
    ]
  },
  "photo.3": {
    "owner": "picture desk",
    "title": "Colour Pass",
    "needs": [
      "photo.2"
    ]
  },
  "photo.4": {
    "owner": "picture desk",
    "title": "Cropping Proof",
    "needs": [
      "photo.3",
      "style"
    ]
  },
  "photo.5": {
    "owner": "picture desk",
    "title": "Spread Review",
    "needs": [
      "photo.4"
    ]
  },
  "copy.1": {
    "owner": "editing",
    "title": "Text Intake",
    "needs": [
      "sources",
      "style"
    ]
  },
  "copy.2": {
    "owner": "editing",
    "title": "Line Review",
    "needs": [
      "copy.1"
    ]
  },
  "copy.3": {
    "owner": "editing",
    "title": "Fact Read",
    "needs": [
      "copy.2"
    ]
  },
  "copy.4": {
    "owner": "editing",
    "title": "Page Proof",
    "needs": [
      "copy.3",
      "style"
    ]
  },
  "copy.5": {
    "owner": "editing",
    "title": "Approval",
    "needs": [
      "copy.4"
    ]
  },
  "art.1": {
    "owner": "illustration",
    "title": "Sketch Board",
    "needs": [
      "sources",
      "style"
    ]
  },
  "art.2": {
    "owner": "illustration",
    "title": "Palette Pass",
    "needs": [
      "art.1"
    ]
  },
  "art.3": {
    "owner": "illustration",
    "title": "Art Revision",
    "needs": [
      "art.2"
    ]
  },
  "art.4": {
    "owner": "illustration",
    "title": "Mounting Proof",
    "needs": [
      "art.3",
      "style"
    ]
  },
  "art.5": {
    "owner": "illustration",
    "title": "Plate Export",
    "needs": [
      "art.4"
    ]
  },
  "layout.1": {
    "owner": "design",
    "title": "Page Index",
    "needs": [
      "sources",
      "style"
    ]
  },
  "layout.2": {
    "owner": "design",
    "title": "Grid Proof",
    "needs": [
      "layout.1"
    ]
  },
  "layout.3": {
    "owner": "design",
    "title": "Type Check",
    "needs": [
      "layout.2"
    ]
  },
  "layout.4": {
    "owner": "design",
    "title": "Figure Order",
    "needs": [
      "layout.3",
      "style"
    ]
  },
  "layout.5": {
    "owner": "design",
    "title": "Ready Pages",
    "needs": [
      "layout.4"
    ]
  },
  "web.1": {
    "owner": "publishing",
    "title": "Edition Stub",
    "needs": [
      "sources",
      "style"
    ]
  },
  "web.2": {
    "owner": "publishing",
    "title": "Link Labels",
    "needs": [
      "web.1"
    ]
  },
  "web.3": {
    "owner": "publishing",
    "title": "Media Placement",
    "needs": [
      "web.2"
    ]
  },
  "web.4": {
    "owner": "publishing",
    "title": "Reading Pass",
    "needs": [
      "web.3",
      "style"
    ]
  },
  "web.5": {
    "owner": "publishing",
    "title": "Archive Surface",
    "needs": [
      "web.4"
    ]
  },
  "press.1": {
    "owner": "print",
    "title": "Print Estimate",
    "needs": [
      "sources",
      "style"
    ]
  },
  "press.2": {
    "owner": "print",
    "title": "Paper Reservation",
    "needs": [
      "press.1"
    ]
  },
  "press.3": {
    "owner": "print",
    "title": "Separation Proof",
    "needs": [
      "press.2"
    ]
  },
  "press.4": {
    "owner": "print",
    "title": "Bound Sample",
    "needs": [
      "press.3",
      "style"
    ]
  },
  "press.5": {
    "owner": "print",
    "title": "Press Run",
    "needs": [
      "press.4"
    ]
  },
  "archive.1": {
    "owner": "archive",
    "title": "Folder Map",
    "needs": [
      "sources",
      "style"
    ]
  },
  "archive.2": {
    "owner": "archive",
    "title": "Intake Label",
    "needs": [
      "archive.1"
    ]
  },
  "archive.3": {
    "owner": "archive",
    "title": "Catalogue Check",
    "needs": [
      "archive.2"
    ]
  },
  "archive.4": {
    "owner": "archive",
    "title": "Transfer Review",
    "needs": [
      "archive.3",
      "style"
    ]
  },
  "archive.5": {
    "owner": "archive",
    "title": "Deposit",
    "needs": [
      "archive.4"
    ]
  },
  "release": {
    "owner": "publisher",
    "title": "Publish the approved issue",
    "needs": [
      "audio.5",
      "photo.5",
      "copy.5",
      "art.5",
      "layout.5",
      "web.5",
      "press.5",
      "archive.5"
    ]
  }
};
export function plan(targets,graph=workflow) {
 const active=new Set(), ready=new Set(), steps=[];
 function visit(id) {
  if(active.has(id))throw new Error("cycle:"+id);
  if(ready.has(id))return;
  if(!Object.hasOwn(graph,id))throw new Error("unknown:"+id);
  active.add(id);
  const {needs}=graph[id];
  for(const dep of needs)visit(dep);
  active.delete(id);
  if(!needs.length)ready.add(id);
  steps.push(id);
 }
 try {
  for(const id of targets)visit(id);
  return {steps,error:null};
 }catch(err){
  return {steps,error:err.message};
 }
}
