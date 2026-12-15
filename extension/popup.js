const $=id=>document.getElementById(id)
const send=data=>chrome.runtime.sendNativeMessage("local.jobpilot",data)
let tab, site, doc, stopped=false
function inspect(value,index,label){
 const text=document.body.innerText
 if(/капч|подтвердите,? что вы (не робот|человек)|проверка безопасности|доступ (временно )?(ограничен|заблокирован)|слишком много запросов|verify you are human|access denied|too many requests|security check|введите код из (смс|sms)|checking your browser/i.test(text)||document.querySelector('iframe[src*="captcha" i],iframe[src*="challenges.cloudflare"],[id*="captcha" i],input[type=password],input[autocomplete="one-time-code"]'))return {stop:true}
 const fields=[...document.querySelectorAll('textarea,input[type=text], [contenteditable=true]')].filter(f=>f.getClientRects().length&&!f.disabled&&!f.readOnly&&!/password|пароль|otp|код подтверждения|телефон|email/i.test([f.name,f.id,f.placeholder,f.autocomplete,f.getAttribute('aria-label')].join(' ')))
 const labels=fields.map(f=>f.labels?.[0]?.innerText||f.getAttribute('aria-label')||f.placeholder||f.closest('fieldset')?.querySelector('legend')?.innerText||'')
 if(value!==undefined){
  const f=fields[index]
  if(!f||labels[index]!==label||(f.isContentEditable?f.innerText:f.value).trim())return {msg:'Поле изменилось или уже заполнено'}
  if(f.isContentEditable) f.textContent=value
  else Object.getOwnPropertyDescriptor(Object.getPrototypeOf(f),'value').set.call(f,value)
  f.dispatchEvent(new Event('input',{bubbles:true}))
  return {msg:'Текст вставлен. Проверьте его перед отправкой.'}
 }
 const jobs=/(^|\.)hh\.ru$/.test(location.hostname)?[...document.querySelectorAll('a[href*="/vacancy/"]')].filter(a=>a.innerText.trim()).slice(0,80).map(a=>({Description:a.closest('[data-qa="vacancy-serp__vacancy"],article')?.innerText.slice(0,700)||"",Title:a.innerText.trim().slice(0,250),URL:a.href.split(/[?#]/)[0]})):[]
 return {labels,jobs,selected:getSelection().toString().trim().slice(0,3000)}
}
async function check(...args){
 const [frame]=await chrome.scripting.executeScript({target:doc?{tabId:tab.id,documentIds:[doc]}:{tabId:tab.id},func:inspect,args})
 doc=frame.documentId
 if(frame.result.stop){
 stopped=true; $('tracking').hidden=true
 $('form').hidden=true
 $('jobs').replaceChildren()
 $('search').disabled=true
 $('status').textContent='Проверка доступа. Работа остановлена. '+(await send({Action:'stop',Site:site})).Status
 return
 }
 return frame.result
}
function safe(fn){return async()=>{try{await fn()}catch(e){$('status').textContent='Не удалось выполнить действие. Проверьте вкладку и подключение JobPilot. '+e.message}}}
$('search').onclick=safe(async()=>{
 if(stopped||doc&&!await check())return
 const r=await send({Action:'search'})
 if(!r.Status||r.Status.startsWith('Ошибка'))throw Error('Проверьте профиль')
 await chrome.tabs.create({url:'https://hh.ru/search/vacancy?text='+encodeURIComponent(r.Status)})
})
safe(async()=>{
 ;[tab]=await chrome.tabs.query({active:true,currentWindow:true})
 if(!tab.url?.startsWith('https://'))return
 site=new URL(tab.url).origin
 const page=await check()
 if(!page)return
 $('form').hidden=false
 if(/(^|\.)hh\.ru$/.test(new URL(site).hostname)&&/^\/vacancy\/\d+\/?$/.test(new URL(tab.url).pathname)){
 $('tracking').hidden=false
 $('track').onclick=safe(async()=>{
 if(stopped||!await check())return
 $('status').textContent=(await send({Action:'track',Site:site+new URL(tab.url).pathname,Reason:$('stage').value})).Status
 })
 }
 $('next').onclick=()=>{
 const i=$('field').selectedIndex+1
 if(i>=page.labels.length){$('status').textContent='Последнее поле';return}
 $('field').selectedIndex=i;$('field').onchange()
 }
 page.labels.forEach((l,i)=>$('field').add(new Option((i+1)+'. '+(l||'Поле без подписи'),i)))
 $('q').value=page.selected||page.labels[0]||''
 $('field').onchange=()=>{$('q').value=page.labels[$('field').selectedIndex];$('a').value='';$('source').textContent=''}
 $('q').oninput=()=>{$('a').value='';$('source').textContent=''}
 $('fill').disabled=!page.labels.length
 for(const action of ['ask','save','fill'])$(action).onclick=safe(async()=>{
  if(stopped)return
  const Question=$('q').value.trim(), Answer=$('a').value.trim(),i=$('field').selectedIndex
  if(!Question||action!=='ask'&&!Answer){$('status').textContent='Заполните необходимые поля';return}
  if(action==='fill'){$('status').textContent=(await check(Answer,i,page.labels[i]))?.msg||$('status').textContent;return}
  if(!await check())return
  const r=await send({Action:action,Site:site,Question,Answer:action==='save'?Answer:''})
  if(stopped||Question!==$('q').value.trim())return
  $('status').textContent=r.Status
  if(action==='ask'){$('a').value=r.Draft;$('source').textContent=r.Source||'Нужен ваш ответ'}
 })
 if(page.jobs.length){
 const r=await send({Action:'rank',Jobs:page.jobs})
 for(const j of (r.Jobs||[]).slice(0,15)){
 const a=document.createElement('a');a.href=j.URL;a.textContent=j.Title+" · "+j.Matches.join(", ");a.target='_blank';a.rel='noopener noreferrer';$('jobs').append(a)
 }
 $('status').textContent=r.Status||'Совпадений по заголовкам: '+(r.Jobs||[]).length
 }
})()
