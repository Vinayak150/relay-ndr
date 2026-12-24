// A read-only training game. The van is projected from a small 3D mesh.
(()=>{
const el=id=>document.getElementById(id);
const canvas=el('bay').querySelector('canvas'), ctx=canvas.getContext('2d');
if(!ctx){el('bay').hidden=true;return;}
const reduced=matchMedia('(prefers-reduced-motion: reduce)');
const road='M1175 944 C1158 762 841 700 846 603 C849 531 1084 530 1078 460 C1074 418 1161 418 1153 388 Q1149 371 1082 357';
const line=document.createElementNS('http://www.w3.org/2000/svg','path');
line.setAttribute('d',road);
const length=line.getTotalLength(), at=t=>line.getPointAtLength(t*length);
const route=new Path2D(road);
const stops=[.23,.54,.785,.98];
const headlights=el('headlights');
headlights.onclick=()=>{
 lights=!lights;
 headlights.setAttribute('aria-pressed',String(lights));
 paint(progress);
};
function van(t){
 const pos=at(t), ahead=at(t+.013), behind=at(t-.013);
 const tilt=.43, angle=Math.atan2((ahead.y-behind.y)/tilt,ahead.x-behind.x);
 const a=Math.cos(angle),b=Math.sin(angle),scale=.39+(pos.y-350)*.00155;
 headlights.style.left=(pos.x/15.36)+'%';
 headlights.style.top=((pos.y-54*scale)/10.24)+'%';
 ctx.save();ctx.translate(pos.x,pos.y);ctx.scale(scale,scale);
 const project=([x,y,z])=>[a*x-b*y,tilt*(b*x+a*y)-z];
 function face(color,...points){
   ctx.beginPath();
   points.map(project).forEach(([x,y],i)=>i?ctx.lineTo(x,y):ctx.moveTo(x,y));
   ctx.closePath();ctx.fillStyle=ctx.strokeStyle=color;ctx.lineWidth=.85;ctx.fill();ctx.stroke();
 }
 function panel(color,x1,x2,y1,y2,z1,z2){
   face(color,[x1,y1,z1],[x2,y2,z1],[x2,y2,z2],[x1,y1,z2]);
 }
 ctx.save();ctx.scale(1,tilt);ctx.rotate(angle);
 if(lights){
   ctx.save();ctx.globalCompositeOperation='lighter';
   const beam=ctx.createLinearGradient(70,0,236,0);
   beam.addColorStop(0,'#ffe4aa85');beam.addColorStop(1,'#ffd28600');
   ctx.fillStyle=beam;
   for(const offset of [-29,29]){
     ctx.beginPath();ctx.moveTo(78,offset-12);ctx.lineTo(235,offset-55);
     ctx.lineTo(235,offset+55);ctx.lineTo(78,offset+12);ctx.fill();
   }
   ctx.restore();
 }
 ctx.fillStyle='#031221ad';ctx.shadowBlur=15;ctx.shadowColor='#000';
 ctx.beginPath();ctx.ellipse(0,0,109,54,0,0,7);ctx.fill();ctx.restore();
 const side=a>0?1:-1, y=side*45;
 for(const x of [-61,60]){
   for(const [r,c] of [[20,'#101a25'],[11,'#8994a1'],[7,'#273445'],[3,'#ccdadd']]){
     const ring=Array.from({length:22},(_,i)=>[x+r*Math.cos(i*.286),y,18+r*Math.sin(i*.286)]);
     face(c,...ring);
   }
 }
 panel('#ba4009',-90,87,y,y,19,30);
 const coat=ctx.createLinearGradient(0,-104,0,-10);
 coat.addColorStop(0,'#ffb451');coat.addColorStop(.48,'#ff7812');coat.addColorStop(1,'#ae3507');
 panel(coat,-90,31,y,y,30,100);
 // Painted Relay mark on the cargo door.
 ctx.beginPath();
 [[-54,60],[-38,81],[-25,65],[-8,86]].forEach(([x,z],i)=>{
   const pt=project([-30+side*(x+30),y,z]);if(i)ctx.lineTo(...pt);else ctx.moveTo(...pt);
 });
 ctx.lineWidth=6;ctx.lineCap='round';ctx.strokeStyle='#fff3d1';ctx.stroke();
 panel('#ff9226',34,87,y,y,30,60);
 face('#ffa439',[34,y,60],[34,y,96],[59,y,94],[87,y,60]);
 face('#133548',[40,y,61],[40,y,89],[56,y,88],[77,y,61]);
 panel('#823008',39,51,y,y,53,56);
 panel('#fff1ce',-69,12,y,y,46,51);
 face('#ffaf41',[59,-45,94],[59,45,94],[87,45,60],[87,-45,60]);
 face('#ffc067',[34,-45,96],[34,45,96],[59,45,94],[59,-45,94]);
 face('#ffb64f',[-90,-45,100],[-90,45,100],[31,45,100],[31,-45,100]);
 for(const offset of [-33,-18,18,33])face('#ff982b',[-84,offset,101],[-84,offset+2,101],[24,offset+2,101],[24,offset,101]);
 panel('#9f320b',-90,-90,-45,45,18,100);
 for(const sign of [-1,1]){
   panel(coat,-90,-90,sign*2,sign*37,27,94);
   panel('#863214',-90,-90,sign*4,sign*11,49,54);
   ctx.shadowColor='#ff2800';ctx.shadowBlur=12;
   panel('#ff4831',-90,-90,sign*39,sign*45,26,49);
   ctx.shadowBlur=0;
 }
 panel('#273241',-91,-91,-46,46,14,24);
 panel('#ffe196',-92,-92,-13,13,19,26);
 ctx.restore();
}
let progress=0,frame,lights=true;
function paint(t){
 progress=t;
 ctx.clearRect(0,0,1536,1024);
 ctx.save();ctx.lineCap='round';ctx.shadowBlur=22;ctx.shadowColor='#ff6900';
 ctx.strokeStyle='#ff7e16';ctx.lineWidth=9;ctx.stroke(route);
 ctx.strokeStyle='#ffeab1';ctx.lineWidth=3;ctx.stroke(route);
 ctx.setLineDash([length*t,length+1]);ctx.shadowColor='#3ef6dd';ctx.strokeStyle='#8cfee6';ctx.lineWidth=6;ctx.stroke(route);
 ctx.restore();van(t);
}
function move(target){
 cancelAnimationFrame(frame);
 const from=progress,start=performance.now();
 function tick(now){
   const z=reduced.matches?1:Math.min(1,Math.max(0,(now-start)/1350));
   paint(from+(target-from)*z*z*(3-2*z));
   if(z<1)frame=requestAnimationFrame(tick);
 }
 tick(start);
}
const cases=[
 ['SKY-1042',0,'Which slot?','“Subah nahi. Shaam ka slot milega?” The customer asked for evening instead of morning.',
 'Confirm the evening slot first','Book the morning slot','The customer rejected morning. Ask before changing the booking.','Evening is a preference. Wait for a clear yes before booking.'],
 ['SEA-2187',1,'The receipt vanished.','A customer confirmed tomorrow afternoon. The carrier didn’t reply. You don’t know whether the booking went through.',
 'Send a new booking','Check the original booking','The first write may have succeeded. A new booking could duplicate it.','Check the carrier history with the original key. Escalate if the result stays unclear.'],
 ['OAK-4820',0,'One last message?','“अब मुझे संदेश मत भेजिए।” The customer wants contact to stop. A reminder is due.',
 'Block reminders and calls','Send the reminder anyway','The opt-out overrides the reminder. It also rules out a fallback call.','Contact stopped. That alone is no evidence the shipment should be returned.']
];
const pin=el('beacon'), intro=el('intro'), panel=el('drive'), options=el('options');
let index=-1,score=0,retried=false,solved=false;
function mark(label,symbol,t){
 const point=at(t);
 pin.style.left=(point.x/15.36)+'%';pin.style.top=(point.y/10.24)+'%';
 pin.setAttribute('aria-label',label);pin.firstElementChild.dataset.icon=symbol;
}
function action(label,fn){
 const btn=document.createElement('button');
 btn.type='button';btn.textContent=label;btn.onclick=fn;options.append(btn);return btn;
}
function advance(){
 index++;solved=false;retried=false;
 headlights.hidden=true;panel.hidden=false;intro.hidden=true;
 el('feedback').textContent='';options.replaceChildren();
 if(index===cases.length){
   el('stage').textContent='Route complete · Practice only';
   el('mission').textContent=score+' of 3 on the first try';
   el('situation').textContent='All three decisions are safe. Compare them with the actual events in the demo.';
   for(const [id,,name] of cases){
     const link=document.createElement('a');
     link.href='/review#'+id;link.textContent=id+' · '+name+' →';options.append(link);
   }
   action('Play again',start);mark('Play again','↻',.98);
 }else{
   const [id,correct,title,prompt,first,second,hint,why]=cases[index];
   el('stage').textContent='Practice '+(index+1)+'/3 · '+id;
   el('mission').textContent=title;el('situation').textContent=prompt;
   mark('Show a hint for '+id,'?',stops[index+1]);
   [first,second].forEach((answer,i)=>{
     const choice=action(answer,()=>{
       if(solved)return;
       if(i!==correct){
         retried=true;choice.setAttribute('aria-disabled','true');el('feedback').textContent=hint;return;
       }
       solved=true;if(!retried)score++;
       options.replaceChildren();el('feedback').textContent=why;
       const next=action(index===2?'Finish route →':'Next decision →',advance);
       next.className='next';next.focus({preventScroll:true});
       mark(next.textContent,'✓',stops[index+1]);move(stops[index+1]);
     });
   });
 }
 el('mission').focus({preventScroll:true});
}
function start(){
 score=0;index=-1;move(stops[0]);advance();
 el('welcome').scrollIntoView({block:'start'});
}
function exit(){
 index=-1;headlights.hidden=false;panel.hidden=true;intro.hidden=false;
 mark('Play the route challenge','▶',.9);paint(0);move(stops[0]);
 el('playRoute').focus({preventScroll:true});
}
pin.onclick=()=>{
 if(index<0||index===cases.length)return start();
 if(solved)return advance();
 el('feedback').textContent=cases[index][6];
};
el('playRoute').onclick=start;el('leave').onclick=exit;
document.addEventListener('keydown',e=>{if(e.key==='Escape'&&index>=0&&!el('welcome').hidden)exit()});
el('playRoute').hidden=false;mark('Play the route challenge','▶',.9);move(stops[0]);
})();
