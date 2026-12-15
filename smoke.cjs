const fs=require('node:fs'),assert=require('node:assert/strict'),vm=require('node:vm')
const code=fs.readFileSync('extension/popup.js','utf8')
const ctx={document:{body:{innerText:'Подтвердите, что вы не робот'},querySelector:()=>null}}
vm.runInNewContext(code.slice(code.indexOf('function inspect'),code.indexOf('async function check')),ctx)
assert.equal(ctx.inspect('answer',0,'').stop,true)
ctx.document.body.innerText='Normal'
ctx.document.querySelector=()=>({})
assert.equal(ctx.inspect().stop,true)
ctx.document.querySelector=()=>null
const field={getClientRects:()=>[1],getAttribute:()=>null,closest:()=>null,isContentEditable:true,innerText:'existing',dispatchEvent:()=>{}}
ctx.document.querySelectorAll=()=>[field]
ctx.inspect('answer',0,'')
assert.equal(field.textContent,undefined)
field.innerText=''
ctx.Event=class{}
ctx.inspect('answer',0,'')
assert.equal(field.textContent,'answer')
const body=Buffer.from(JSON.stringify({Action:'rank',Jobs:[{Title:'Python',URL:'https://hh.ru/vacancy/23'}]}))
const size=Buffer.alloc(4);size.writeUInt32LE(body.length)
const out=require('node:child_process').execFileSync('./jobpilot.exe',[],{input:Buffer.concat([size,body])})
assert.equal(out.readUInt32LE(),out.length-4)
assert.equal(JSON.parse(out.subarray(4)).Jobs[0].Title,'Python')
console.log('OK: stop, empty fields, native messaging')
