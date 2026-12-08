from pathlib import Path
import re,json,asyncio
from playwright.async_api import async_playwright
import os
root=Path(__file__).resolve().parents[1]/'apps/web'; assets=root/'assets'
output=Path(os.environ.get('SENTRY_UI_OUTPUT','/tmp/sentry-ui-checks')); output.mkdir(parents=True,exist_ok=True)
html=(root/'index.html').read_text().replace('<link rel="stylesheet" href="assets/app.css">','<style>'+(assets/'app.css').read_text()+'</style>')
# Inline the exact source for isolated rendering; no production data or fixture injection in distributed assets.
chunks=[]
for name in ['crypto.mjs','icons.mjs','model.mjs','app.mjs']:
 s=(assets/name).read_text();s=re.sub(r'^import .*?;\s*$', '',s,flags=re.M);s=re.sub(r'^export ', '',s,flags=re.M);chunks.append(s)
fixture="""
window.uiFixture=()=>{key={};records=[
{id:'AAAAAAAAAAAAAAAAAAAAAAAA',title:'Example Mail',kind:'Login',email:'personal@example.test',url:'mail.example.test',secret:'fictional-short',loginMethod:'Password',favorite:true},
{id:'BBBBBBBBBBBBBBBBBBBBBBBB',title:'Example Workspace',kind:'Login',email:'work@example.test',url:'work.example.test',secret:'fictional-short',loginMethod:'Password',favorite:false},
{id:'CCCCCCCCCCCCCCCCCCCCCCCC',title:'Example Notes',kind:'Note',email:'',url:'',secret:'fictional note',loginMethod:'Password',favorite:false},
{id:'DDDDDDDDDDDDDDDDDDDDDDDD',title:'Test API',kind:'Developer',email:'',url:'example.test',secret:'fictional-key',loginMethod:'Password',favorite:false}];page='Home';selection=null;detailOpen=false;filter='All';search='';events=[{label:'Vault unlocked',time:new Date().toISOString()}];prefs={advanced:true,timeout:5};stored=null;error='';storageError='';render()};
"""
html=html.replace('<script type="module" src="assets/app.mjs"></script>','<script>'+'\n'.join(chunks)+fixture+'</script>')
async def check_dialog(pg,w,h,title):
 d=pg.locator('dialog')
 assert await d.is_visible(), (w,h,title,'dialog not visible')
 assert await pg.locator('#dialog-title').inner_text()==title,(w,h,title)
 g=await pg.evaluate("""()=>{const d=document.querySelector('dialog'),n=document.querySelector('.bottomnav'),b=d.getBoundingClientRect(),r=n.getBoundingClientRect();return {top:b.top,bottom:b.bottom,left:b.left,right:b.right,navTop:r.top,navHeight:r.height,viewport:innerHeight,scrollHeight:d.scrollHeight,clientHeight:d.clientHeight,focus:d.contains(document.activeElement),clip:getComputedStyle(d,'::backdrop').clipPath}}""")
 assert g['focus'], (w,h,title,'modal lost focus')
 assert g['top']>=-1 and g['bottom']<=h+1 and g['left']>=-1 and g['right']<=w+1,(w,h,title,g)
 if w<=800:
  assert g['navHeight']>=63 and abs(g['navTop']-g['bottom']-8)<1.5,(w,h,title,g)
  assert g['clip']!='none',(w,h,title,'backdrop covers navigation',g)
 else:
  assert g['navHeight']==0,(w,h,title,g)
  assert abs((g['top']+g['bottom'])/2-h/2)<2,(w,h,title,g)
 return g

async def main():
 async with async_playwright() as p:
  b=await p.chromium.launch(executable_path=os.environ.get('CHROMIUM_PATH'),args=['--no-sandbox']); total=0; dialog_total=0
  for w,h in [(1440,960),(390,844),(320,700),(430,932),(667,375),(320,480)]:
   pg=await b.new_page(viewport={'width':w,'height':h},device_scale_factor=1); errs=[];pg.on('pageerror',lambda exc:errs.append(str(exc)))
   await pg.set_content(html); await pg.wait_for_function("typeof uiFixture==='function'")
   assert await pg.locator('h1').inner_text()=='Create your vault'
   if w==390: await pg.screenshot(path=str(output/'setup.png'))
   await pg.evaluate('uiFixture()');
   for name in ['Home','Vault','Identity Map','Security Center','Secure Sharing','Devices & Activity','Developer Vault','Trust Center','Recovery & Data','Settings','More']:
    await pg.evaluate('(p)=>go(p)',name)
    assert await pg.locator('h1').inner_text()==name,(w,name)
    assert await pg.evaluate('document.documentElement.scrollWidth<=innerWidth'),(w,name,'overflow')
    text=await pg.locator('#app').inner_text();assert not any(x in text for x in ['Page flows','Mobile preview','Back to desktop','Encrypted Vault','Lab ·']), (w,name)
    total+=1
   await pg.evaluate("go('Home')")
   if w==1440: await pg.screenshot(path=str(output/'desktop.png'))
   if w==390: await pg.screenshot(path=str(output/'mobile.png'))
   await pg.get_by_role('button',name='Add item',exact=True).click()
   g=await check_dialog(pg,w,h,'Add item');dialog_total+=1
   if h<=480:
    assert g['scrollHeight']>g['clientHeight'],(w,h,g)
    await pg.locator('dialog').evaluate('(d)=>{d.scrollTop=d.scrollHeight}')
    assert await pg.locator('dialog').evaluate('(d)=>d.scrollTop>0')
   if w==390: await pg.screenshot(path=str(output/'mobile-add.png'))
   if w==1440: await pg.screenshot(path=str(output/'desktop-add.png'))
   await pg.get_by_role('button',name='Cancel',exact=True).click();assert not await pg.locator('dialog').is_visible()
   # The review sheet uses the real record and opens its actual edit form.
   await pg.evaluate("go('Security Center')")
   await pg.locator('.issue').first.get_by_role('button',name='Review').click()
   await check_dialog(pg,w,h,'Review password');dialog_total+=1
   if w==390: await pg.screenshot(path=str(output/'mobile-review.png'))
   if w==1440: await pg.screenshot(path=str(output/'desktop-review.png'))
   if w==320 and h==480: await pg.screenshot(path=str(output/'small-mobile-review.png'))
   await pg.get_by_role('button',name='Edit saved item').click()
   await check_dialog(pg,w,h,'Edit item');dialog_total+=1
   await pg.get_by_role('button',name='Cancel',exact=True).click()
   assert not await pg.locator('dialog').is_visible()
   assert await pg.locator('.issue').first.get_by_role('button',name='Review').evaluate('(b)=>document.activeElement===b')
   await pg.get_by_role('button',name='Password generator').click()
   await check_dialog(pg,w,h,'Password generator');dialog_total+=1
   await pg.get_by_role('button',name='Close',exact=True).click()
   await pg.evaluate("go('Recovery & Data')")
   await pg.get_by_role('button',name='Restore backup').click()
   await check_dialog(pg,w,h,'Restore backup');dialog_total+=1
   await pg.get_by_role('button',name='Close',exact=True).click()
   await pg.evaluate("go('Trust Center')")
   await pg.get_by_role('button',name='Import proof').click()
   await check_dialog(pg,w,h,'Import proof');dialog_total+=1
   await pg.get_by_role('button',name='Close',exact=True).click()
   await pg.evaluate("go('Secure Sharing')")
   await pg.get_by_role('button',name='Import encrypted file').click()
   await check_dialog(pg,w,h,'Import encrypted file');dialog_total+=1
   await pg.get_by_role('button',name='Close',exact=True).click()
   await pg.evaluate("go('Developer Vault')")
   await pg.get_by_role('button',name='Add secret').click()
   await check_dialog(pg,w,h,'Add secret');dialog_total+=1
   await pg.get_by_role('button',name='Cancel',exact=True).click()
   await pg.evaluate("go('Vault')");await pg.locator('#vault-search').fill('Workspace');assert await pg.locator('#vault-rows .item').count()==1
   await pg.locator('#vault-rows .item').click();assert await pg.locator('.detail-title').inner_text()=='Example Workspace';assert await pg.locator('#secret-value').inner_text()=='••••••••••••'
   await pg.get_by_role('button',name='Reveal secret',exact=True).click();assert await pg.locator('#secret-value').inner_text()=='fictional-short'
   await pg.get_by_role('button',name='Share',exact=True).click();await check_dialog(pg,w,h,'Share encrypted file');dialog_total+=1;await pg.get_by_role('button',name='Cancel',exact=True).click()
   await pg.get_by_role('button',name='Delete',exact=True).click();await check_dialog(pg,w,h,'Delete item');dialog_total+=1;await pg.get_by_role('button',name='Cancel',exact=True).click()
   await pg.get_by_role('button',name='Lock vault',exact=True).last.click();assert await pg.locator('h1').inner_text()=='Create your vault';assert 'fictional-short' not in await pg.locator('body').inner_text()
   assert not errs,errs
   await pg.close()
  await b.close();print('PASS:',total,'page/viewport renders;',dialog_total,'dialog geometry/focus checks; review/edit, scrolling, search, reveal, lock; no page errors.')
asyncio.run(main())
