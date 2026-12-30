var at=Object.defineProperty;var qe=(i,e,t)=>()=>{if(t)throw t[0];try{return i&&(e=i(i=0)),e}catch(r){throw t=[r],r}};var ot=(i,e)=>{for(var t in e)at(i,t,{get:e[t],enumerable:!0})};var Xe,Qe=qe(()=>{Xe=(function(){"use strict";let i=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:i,afterNodeAdded:i,beforeNodeMorphed:i,afterNodeMorphed:i,beforeNodeRemoved:i,afterNodeRemoved:i,beforeAttributeUpdated:i},head:{style:"merge",shouldPreserve:f=>f.getAttribute("im-preserve")==="true",shouldReAppend:f=>f.getAttribute("im-re-append")==="true",shouldRemove:i,afterHeadMorphed:i},restoreFocus:!0};function t(f,b,_={}){f=g(f);let x=v(b),C=A(f,x,_),w=n(C,()=>m(C,f,x,l=>l.morphStyle==="innerHTML"?(o(l,f,x),Array.from(f.childNodes)):r(l,f,x)));return C.pantry.remove(),w}function r(f,b,_){let x=v(b);return o(f,x,_,b,b.nextSibling),Array.from(x.childNodes)}function n(f,b){if(!f.config.restoreFocus)return b();let _=document.activeElement;if(!(_ instanceof HTMLInputElement||_ instanceof HTMLTextAreaElement))return b();let{id:x,selectionStart:C,selectionEnd:w}=_,l=b();return x&&x!==document.activeElement?.getAttribute("id")&&(_=f.target.querySelector(`[id="${x}"]`),_?.focus()),_&&!_.selectionEnd&&w&&_.setSelectionRange(C,w),l}let o=(function(){function f(s,a,c,u=null,$=null){a instanceof HTMLTemplateElement&&c instanceof HTMLTemplateElement&&(a=a.content,c=c.content),u||=a.firstChild;for(let y of c.childNodes){if(u&&u!=$){let P=_(s,y,u,$);if(P){P!==u&&C(s,u,P),h(P,y,s),u=P.nextSibling;continue}}if(y instanceof Element){let P=y.getAttribute("id");if(s.persistentIds.has(P)){let R=w(a,P,u,s);h(R,y,s),u=R.nextSibling;continue}}let S=b(a,y,u,s);S&&(u=S.nextSibling)}for(;u&&u!=$;){let y=u;u=u.nextSibling,x(s,y)}}function b(s,a,c,u){if(u.callbacks.beforeNodeAdded(a)===!1)return null;if(u.idMap.has(a)){let $=document.createElement(a.tagName);return s.insertBefore($,c),h($,a,u),u.callbacks.afterNodeAdded($),$}else{let $=document.importNode(a,!0);return s.insertBefore($,c),u.callbacks.afterNodeAdded($),$}}let _=(function(){function s(u,$,y,S){let P=null,R=$.nextSibling,ke=0,L=y;for(;L&&L!=S;){if(c(L,$)){if(a(u,L,$))return L;P===null&&(u.idMap.has(L)||(P=L))}if(P===null&&R&&c(L,R)&&(ke++,R=R.nextSibling,ke>=2&&(P=void 0)),u.activeElementAndParents.includes(L))break;L=L.nextSibling}return P||null}function a(u,$,y){let S=u.idMap.get($),P=u.idMap.get(y);if(!P||!S)return!1;for(let R of S)if(P.has(R))return!0;return!1}function c(u,$){let y=u,S=$;return y.nodeType===S.nodeType&&y.tagName===S.tagName&&(!y.getAttribute?.("id")||y.getAttribute?.("id")===S.getAttribute?.("id"))}return s})();function x(s,a){if(s.idMap.has(a))p(s.pantry,a,null);else{if(s.callbacks.beforeNodeRemoved(a)===!1)return;a.parentNode?.removeChild(a),s.callbacks.afterNodeRemoved(a)}}function C(s,a,c){let u=a;for(;u&&u!==c;){let $=u;u=u.nextSibling,x(s,$)}return u}function w(s,a,c,u){let $=u.target.getAttribute?.("id")===a&&u.target||u.target.querySelector(`[id="${a}"]`)||u.pantry.querySelector(`[id="${a}"]`);return l($,u),p(s,$,c),$}function l(s,a){let c=s.getAttribute("id");for(;s=s.parentNode;){let u=a.idMap.get(s);u&&(u.delete(c),u.size||a.idMap.delete(s))}}function p(s,a,c){if(s.moveBefore)try{s.moveBefore(a,c)}catch{s.insertBefore(a,c)}else s.insertBefore(a,c)}return f})(),h=(function(){function f(l,p,s){return s.ignoreActive&&l===document.activeElement?null:(s.callbacks.beforeNodeMorphed(l,p)===!1||(l instanceof HTMLHeadElement&&s.head.ignore||(l instanceof HTMLHeadElement&&s.head.style!=="morph"?d(l,p,s):(b(l,p,s),w(l,s)||o(s,l,p))),s.callbacks.afterNodeMorphed(l,p)),l)}function b(l,p,s){let a=p.nodeType;if(a===1){let c=l,u=p,$=c.attributes,y=u.attributes;for(let S of y)C(S.name,c,"update",s)||c.getAttribute(S.name)!==S.value&&c.setAttribute(S.name,S.value);for(let S=$.length-1;0<=S;S--){let P=$[S];if(P&&!u.hasAttribute(P.name)){if(C(P.name,c,"remove",s))continue;c.removeAttribute(P.name)}}w(c,s)||_(c,u,s)}(a===8||a===3)&&l.nodeValue!==p.nodeValue&&(l.nodeValue=p.nodeValue)}function _(l,p,s){if(l instanceof HTMLInputElement&&p instanceof HTMLInputElement&&p.type!=="file"){let a=p.value,c=l.value;x(l,p,"checked",s),x(l,p,"disabled",s),p.hasAttribute("value")?c!==a&&(C("value",l,"update",s)||(l.setAttribute("value",a),l.value=a)):C("value",l,"remove",s)||(l.value="",l.removeAttribute("value"))}else if(l instanceof HTMLOptionElement&&p instanceof HTMLOptionElement)x(l,p,"selected",s);else if(l instanceof HTMLTextAreaElement&&p instanceof HTMLTextAreaElement){let a=p.value,c=l.value;if(C("value",l,"update",s))return;a!==c&&(l.value=a),l.firstChild&&l.firstChild.nodeValue!==a&&(l.firstChild.nodeValue=a)}}function x(l,p,s,a){let c=p[s],u=l[s];if(c!==u){let $=C(s,l,"update",a);$||(l[s]=p[s]),c?$||l.setAttribute(s,""):C(s,l,"remove",a)||l.removeAttribute(s)}}function C(l,p,s,a){return l==="value"&&a.ignoreActiveValue&&p===document.activeElement?!0:a.callbacks.beforeAttributeUpdated(l,p,s)===!1}function w(l,p){return!!p.ignoreActiveValue&&l===document.activeElement&&l!==document.body}return f})();function m(f,b,_,x){if(f.head.block){let C=b.querySelector("head"),w=_.querySelector("head");if(C&&w){let l=d(C,w,f);return Promise.all(l).then(()=>{let p=Object.assign(f,{head:{block:!1,ignore:!0}});return x(p)})}}return x(f)}function d(f,b,_){let x=[],C=[],w=[],l=[],p=new Map;for(let a of b.children)p.set(a.outerHTML,a);for(let a of f.children){let c=p.has(a.outerHTML),u=_.head.shouldReAppend(a),$=_.head.shouldPreserve(a);c||$?u?C.push(a):(p.delete(a.outerHTML),w.push(a)):_.head.style==="append"?u&&(C.push(a),l.push(a)):_.head.shouldRemove(a)!==!1&&C.push(a)}l.push(...p.values());let s=[];for(let a of l){let c=document.createRange().createContextualFragment(a.outerHTML).firstChild;if(_.callbacks.beforeNodeAdded(c)!==!1){if("href"in c&&c.href||"src"in c&&c.src){let u,$=new Promise(function(y){u=y});c.addEventListener("load",function(){u()}),s.push($)}f.appendChild(c),_.callbacks.afterNodeAdded(c),x.push(c)}}for(let a of C)_.callbacks.beforeNodeRemoved(a)!==!1&&(f.removeChild(a),_.callbacks.afterNodeRemoved(a));return _.head.afterHeadMorphed(f,{added:x,kept:w,removed:C}),s}let A=(function(){function f(s,a,c){let{persistentIds:u,idMap:$}=l(s,a),y=b(c),S=y.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(S))throw`Do not understand how to morph style ${S}`;return{target:s,newContent:a,config:y,morphStyle:S,ignoreActive:y.ignoreActive,ignoreActiveValue:y.ignoreActiveValue,restoreFocus:y.restoreFocus,idMap:$,persistentIds:u,pantry:_(),activeElementAndParents:x(s),callbacks:y.callbacks,head:y.head}}function b(s){let a=Object.assign({},e);return Object.assign(a,s),a.callbacks=Object.assign({},e.callbacks,s.callbacks),a.head=Object.assign({},e.head,s.head),a}function _(){let s=document.createElement("div");return s.hidden=!0,document.body.insertAdjacentElement("afterend",s),s}function x(s){let a=[],c=document.activeElement;if(c?.tagName!=="BODY"&&s.contains(c))for(;c&&(a.push(c),c!==s);)c=c.parentElement;return a}function C(s){let a=Array.from(s.querySelectorAll("[id]"));return s.getAttribute?.("id")&&a.push(s),a}function w(s,a,c,u){for(let $ of u){let y=$.getAttribute("id");if(a.has(y)){let S=$;for(;S;){let P=s.get(S);if(P==null&&(P=new Set,s.set(S,P)),P.add(y),S===c)break;S=S.parentElement}}}}function l(s,a){let c=C(s),u=C(a),$=p(c,u),y=new Map;w(y,$,s,c);let S=a.__idiomorphRoot||a;return w(y,$,S,u),{persistentIds:$,idMap:y}}function p(s,a){let c=new Set,u=new Map;for(let{id:y,tagName:S}of s)u.has(y)?c.add(y):u.set(y,S);let $=new Set;for(let{id:y,tagName:S}of a)$.has(y)?c.add(y):u.get(y)===S&&$.add(y);for(let y of c)$.delete(y);return $}return f})(),{normalizeElement:g,normalizeParent:v}=(function(){let f=new WeakSet;function b(w){return w instanceof Document?w.documentElement:w}function _(w){if(w==null)return document.createElement("div");if(typeof w=="string")return _(C(w));if(f.has(w))return w;if(w instanceof Node){if(w.parentNode)return new x(w);{let l=document.createElement("div");return l.append(w),l}}else{let l=document.createElement("div");for(let p of[...w])l.append(p);return l}}class x{constructor(l){this.originalNode=l,this.realParentNode=l.parentNode,this.previousSibling=l.previousSibling,this.nextSibling=l.nextSibling}get childNodes(){let l=[],p=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;p&&p!=this.nextSibling;)l.push(p),p=p.nextSibling;return l}querySelectorAll(l){return this.childNodes.reduce((p,s)=>{if(s instanceof Element){s.matches(l)&&p.push(s);let a=s.querySelectorAll(l);for(let c=0;c<a.length;c++)p.push(a[c])}return p},[])}insertBefore(l,p){return this.realParentNode.insertBefore(l,p)}moveBefore(l,p){return this.realParentNode.moveBefore(l,p)}get __idiomorphRoot(){return this.originalNode}}function C(w){let l=new DOMParser,p=w.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(p.match(/<\/html>/)||p.match(/<\/head>/)||p.match(/<\/body>/)){let s=l.parseFromString(w,"text/html");if(p.match(/<\/html>/))return f.add(s),s;{let a=s.firstChild;return a&&f.add(a),a}}else{let a=l.parseFromString("<body><template>"+w+"</template></body>","text/html").body.querySelector("template").content;return f.add(a),a}}return{normalizeElement:b,normalizeParent:_}})();return{morph:t,defaults:e}})()});var tt={};ot(tt,{appBase:()=>et,decodeBase64:()=>ue,escapeHtml:()=>$t,normalizePath:()=>Ze,swapContext:()=>Ee,viewPath:()=>_t,waitForEngine:()=>yt});function ue(i){if(!i)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(i),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function $t(i){var e=document.createElement("div");return e.textContent=i,e.innerHTML}function Ze(i){return i?i.charAt(0)==="/"?i:"/"+i:"/"}function et(){var i=document.querySelector("base");if(!i||!i.href)return"";var e=new URL(i.href,window.location.href).pathname;return e==="/"?"":e.replace(/\/+$/,"")}function _t(){var i=et(),e=window.location.pathname||"/";return i&&(e===i||e.indexOf(i+"/")===0)&&(e=e.slice(i.length)),Ze(e)}function yt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Ee(i,e){if(!i)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(i,"text/html"),r=t.querySelector("bn-context"),n=document.querySelector("bn-context");return r?n?(At(n,r),Xe.morph(n,r.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(o,h,m){if(o==="class"&&h.tagName&&h.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function At(i,e){for(var t=0;t<e.attributes.length;t++){var r=e.attributes[t];r.name!=="class"&&i.getAttribute(r.name)!==r.value&&i.setAttribute(r.name,r.value)}for(var n=i.attributes.length-1;n>=0;n--){var o=i.attributes[n].name;o!=="class"&&(e.hasAttribute(o)||i.removeAttribute(o))}}var Pe=qe(()=>{Qe()});var re=globalThis,ie=re.ShadowRoot&&(re.ShadyCSS===void 0||re.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,ve=Symbol(),Re=new WeakMap,Y=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==ve)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(ie&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=Re.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&Re.set(t,e))}return e}toString(){return this.cssText}},Le=i=>new Y(typeof i=="string"?i:i+"",void 0,ve),G=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,n,o)=>r+(h=>{if(h._$cssResult$===!0)return h.cssText;if(typeof h=="number")return h;throw Error("Value passed to 'css' function must be a 'css' function result: "+h+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+i[o+1],i[0]);return new Y(t,i,ve)},Oe=(i,e)=>{if(ie)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),n=re.litNonce;n!==void 0&&r.setAttribute("nonce",n),r.textContent=t.cssText,i.appendChild(r)}},ge=ie?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return Le(t)})(i):i;var{is:lt,defineProperty:dt,getOwnPropertyDescriptor:ht,getOwnPropertyNames:ct,getOwnPropertySymbols:ut,getPrototypeOf:pt}=Object,ne=globalThis,He=ne.trustedTypes,ft=He?He.emptyScript:"",mt=ne.reactiveElementPolyfillSupport,J=(i,e)=>i,be={toAttribute(i,e){switch(e){case Boolean:i=i?ft:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},Ue=(i,e)=>!lt(i,e),Be={attribute:!0,type:String,converter:be,reflect:!1,useDefault:!1,hasChanged:Ue};Symbol.metadata??=Symbol("metadata"),ne.litPropertyMetadata??=new WeakMap;var H=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Be){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),n=this.getPropertyDescriptor(e,r,t);n!==void 0&&dt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,r){let{get:n,set:o}=ht(this.prototype,e)??{get(){return this[t]},set(h){this[t]=h}};return{get:n,set(h){let m=n?.call(this);o?.call(this,h),this.requestUpdate(e,m,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Be}static _$Ei(){if(this.hasOwnProperty(J("elementProperties")))return;let e=pt(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(J("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(J("properties"))){let t=this.properties,r=[...ct(t),...ut(t)];for(let n of r)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,n]of t)this.elementProperties.set(r,n)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let n=this._$Eu(t,r);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let n of r)t.unshift(ge(n))}else e!==void 0&&t.push(ge(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Oe(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,r);if(n!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:be).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(n):this.setAttribute(n,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,n=r._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let o=r.getPropertyOptions(n),h=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:be;this._$Em=n;let m=h.fromAttribute(t,o.type);this[n]=m??this._$Ej?.get(n)??m,this._$Em=null}}requestUpdate(e,t,r,n=!1,o){if(e!==void 0){let h=this.constructor;if(n===!1&&(o=this[e]),r??=h.getPropertyOptions(e),!((r.hasChanged??Ue)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(h._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:n,wrapped:o},h){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,h??t??this[e]),o!==!0||h!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,o]of this._$Ep)this[n]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[n,o]of r){let{wrapped:h}=o,m=this[n];h!==!0||this._$AL.has(n)||m===void 0||this.C(n,void 0,o,m)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};H.elementStyles=[],H.shadowRootOptions={mode:"open"},H[J("elementProperties")]=new Map,H[J("finalized")]=new Map,mt?.({ReactiveElement:H}),(ne.reactiveElementVersions??=[]).push("2.1.2");var _e=globalThis,Ne=i=>i,se=_e.trustedTypes,Ie=se?se.createPolicy("lit-html",{createHTML:i=>i}):void 0,ye="$lit$",B=`lit$${Math.random().toFixed(9).slice(2)}$`,Ae="?"+B,vt=`<${Ae}>`,I=document,Q=()=>I.createComment(""),Z=i=>i===null||typeof i!="object"&&typeof i!="function",we=Array.isArray,We=i=>we(i)||typeof i?.[Symbol.iterator]=="function",$e=`[ 	
\f\r]`,X=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,ze=/-->/g,De=/>/g,U=RegExp(`>|${$e}(?:([^\\s"'>=/]+)(${$e}*=${$e}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Fe=/'/g,je=/"/g,Ke=/^(?:script|style|textarea|title)$/i,Se=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),E=Se(1),kt=Se(2),qt=Se(3),k=Symbol.for("lit-noChange"),T=Symbol.for("lit-nothing"),Ve=new WeakMap,N=I.createTreeWalker(I,129);function Ye(i,e){if(!we(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return Ie!==void 0?Ie.createHTML(e):e}var Ge=(i,e)=>{let t=i.length-1,r=[],n,o=e===2?"<svg>":e===3?"<math>":"",h=X;for(let m=0;m<t;m++){let d=i[m],A,g,v=-1,f=0;for(;f<d.length&&(h.lastIndex=f,g=h.exec(d),g!==null);)f=h.lastIndex,h===X?g[1]==="!--"?h=ze:g[1]!==void 0?h=De:g[2]!==void 0?(Ke.test(g[2])&&(n=RegExp("</"+g[2],"g")),h=U):g[3]!==void 0&&(h=U):h===U?g[0]===">"?(h=n??X,v=-1):g[1]===void 0?v=-2:(v=h.lastIndex-g[2].length,A=g[1],h=g[3]===void 0?U:g[3]==='"'?je:Fe):h===je||h===Fe?h=U:h===ze||h===De?h=X:(h=U,n=void 0);let b=h===U&&i[m+1].startsWith("/>")?" ":"";o+=h===X?d+vt:v>=0?(r.push(A),d.slice(0,v)+ye+d.slice(v)+B+b):d+B+(v===-2?m:b)}return[Ye(i,o+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},ee=class i{constructor({strings:e,_$litType$:t},r){let n;this.parts=[];let o=0,h=0,m=e.length-1,d=this.parts,[A,g]=Ge(e,t);if(this.el=i.createElement(A,r),N.currentNode=this.el.content,t===2||t===3){let v=this.el.content.firstChild;v.replaceWith(...v.childNodes)}for(;(n=N.nextNode())!==null&&d.length<m;){if(n.nodeType===1){if(n.hasAttributes())for(let v of n.getAttributeNames())if(v.endsWith(ye)){let f=g[h++],b=n.getAttribute(v).split(B),_=/([.?@])?(.*)/.exec(f);d.push({type:1,index:o,name:_[2],strings:b,ctor:_[1]==="."?oe:_[1]==="?"?le:_[1]==="@"?de:D}),n.removeAttribute(v)}else v.startsWith(B)&&(d.push({type:6,index:o}),n.removeAttribute(v));if(Ke.test(n.tagName)){let v=n.textContent.split(B),f=v.length-1;if(f>0){n.textContent=se?se.emptyScript:"";for(let b=0;b<f;b++)n.append(v[b],Q()),N.nextNode(),d.push({type:2,index:++o});n.append(v[f],Q())}}}else if(n.nodeType===8)if(n.data===Ae)d.push({type:2,index:o});else{let v=-1;for(;(v=n.data.indexOf(B,v+1))!==-1;)d.push({type:7,index:o}),v+=B.length-1}o++}}static createElement(e,t){let r=I.createElement("template");return r.innerHTML=e,r}};function z(i,e,t=i,r){if(e===k)return e;let n=r!==void 0?t._$Co?.[r]:t._$Cl,o=Z(e)?void 0:e._$litDirective$;return n?.constructor!==o&&(n?._$AO?.(!1),o===void 0?n=void 0:(n=new o(i),n._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=n:t._$Cl=n),n!==void 0&&(e=z(i,n._$AS(i,e.values),n,r)),e}var ae=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,n=(e?.creationScope??I).importNode(t,!0);N.currentNode=n;let o=N.nextNode(),h=0,m=0,d=r[0];for(;d!==void 0;){if(h===d.index){let A;d.type===2?A=new W(o,o.nextSibling,this,e):d.type===1?A=new d.ctor(o,d.name,d.strings,this,e):d.type===6&&(A=new he(o,this,e)),this._$AV.push(A),d=r[++m]}h!==d?.index&&(o=N.nextNode(),h++)}return N.currentNode=I,n}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},W=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,n){this.type=2,this._$AH=T,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=z(this,e,t),Z(e)?e===T||e==null||e===""?(this._$AH!==T&&this._$AR(),this._$AH=T):e!==this._$AH&&e!==k&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):We(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==T&&Z(this._$AH)?this._$AA.nextSibling.data=e:this.T(I.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,n=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=ee.createElement(Ye(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===n)this._$AH.p(t);else{let o=new ae(n,this),h=o.u(this.options);o.p(t),this.T(h),this._$AH=o}}_$AC(e){let t=Ve.get(e.strings);return t===void 0&&Ve.set(e.strings,t=new ee(e)),t}k(e){we(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,n=0;for(let o of e)n===t.length?t.push(r=new i(this.O(Q()),this.O(Q()),this,this.options)):r=t[n],r._$AI(o),n++;n<t.length&&(this._$AR(r&&r._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=Ne(e).nextSibling;Ne(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},D=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,n,o){this.type=1,this._$AH=T,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=T}_$AI(e,t=this,r,n){let o=this.strings,h=!1;if(o===void 0)e=z(this,e,t,0),h=!Z(e)||e!==this._$AH&&e!==k,h&&(this._$AH=e);else{let m=e,d,A;for(e=o[0],d=0;d<o.length-1;d++)A=z(this,m[r+d],t,d),A===k&&(A=this._$AH[d]),h||=!Z(A)||A!==this._$AH[d],A===T?e=T:e!==T&&(e+=(A??"")+o[d+1]),this._$AH[d]=A}h&&!n&&this.j(e)}j(e){e===T?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},oe=class extends D{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===T?void 0:e}},le=class extends D{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==T)}},de=class extends D{constructor(e,t,r,n,o){super(e,t,r,n,o),this.type=5}_$AI(e,t=this){if((e=z(this,e,t,0)??T)===k)return;let r=this._$AH,n=e===T&&r!==T||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==T&&(r===T||n);n&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},he=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){z(this,e)}},Je={M:ye,P:B,A:Ae,C:1,L:Ge,R:ae,D:We,V:z,I:W,H:D,N:le,U:de,B:oe,F:he},gt=_e.litHtmlPolyfillSupport;gt?.(ee,W),(_e.litHtmlVersions??=[]).push("3.3.2");var ce=(i,e,t)=>{let r=t?.renderBefore??e,n=r._$litPart$;if(n===void 0){let o=t?.renderBefore??null;r._$litPart$=n=new W(e.insertBefore(Q(),o),o,void 0,t??{})}return n._$AI(i),n};var xe=globalThis,O=class extends H{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=ce(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return k}};O._$litElement$=!0,O.finalized=!0,xe.litElementHydrateSupport?.({LitElement:O});var bt=xe.litElementPolyfillSupport;bt?.({LitElement:O});(xe.litElementVersions??=[]).push("4.2.2");Pe();function rt(i){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,r()},0))}function r(){var m=document.querySelector("bn-context");if(m){var d=getComputedStyle(m),A=m.clientWidth-parseFloat(d.paddingLeft)-parseFloat(d.paddingRight);if(!(A<=0)){var g=m.querySelectorAll(":scope > bn-layout-page");g.forEach(function(v){var f=v.offsetWidth,b=v.offsetHeight;if(!(f<=0)){var _=Math.min(1,A/f);v.style.setProperty("--bino-fit-scale",String(_)),v.style.setProperty("--bino-fit-w",f+"px"),v.style.setProperty("--bino-fit-h",b+"px");var x=Math.min(g[0].offsetWidth/f,g[0].offsetHeight/b);v.style.setProperty("--bino-print-zoom",String(x<1?x*.99:1))}})}}}var n=new ResizeObserver(t);n.observe(i);var o=new ResizeObserver(t);function h(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(m){o.observe(m)}),t()}return{rebind:h,schedule:t}}var F={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},it=i=>(...e)=>({_$litDirective$:i,values:e}),pe=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:Jt}=Je;var nt=i=>i.strings===void 0;var wt={},st=(i,e=wt)=>i._$AH=e;var M=it(class extends pe{constructor(i){if(super(i),i.type!==F.PROPERTY&&i.type!==F.ATTRIBUTE&&i.type!==F.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!nt(i))throw Error("`live` bindings can only contain a single expression")}render(i){return i}update(i,[e]){if(e===k||e===T)return e;let t=i.element,r=i.name;if(i.type===F.PROPERTY){if(e===t[r])return k}else if(i.type===F.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(r))return k}else if(i.type===F.ATTRIBUTE&&t.getAttribute(r)===e+"")return k;return st(i),e}});var St="Enter a valid value.",Ce=class extends O{static properties={routes:{type:Object},queryParams:{type:Array},missingParams:{type:Array},invalidParams:{type:Array},currentPath:{type:String,attribute:"current-path"},readAt:{type:String},mode:{type:String,reflect:!0},open:{type:Boolean,reflect:!0},_loading:{state:!0},_errors:{state:!0},_serverMissing:{state:!0}};static styles=G`
    :host {
      width: var(--bino-sidebar-width);
      min-width: var(--bino-sidebar-width);
      background: var(--bino-surface);
      border-right: 1px solid var(--bino-border);
      padding: var(--bino-space-md);
      /* clear the shell's floating sidebar toggle */
      padding-top: calc(44px + var(--bino-space-md) + env(safe-area-inset-top, 0px));
      padding-left: calc(var(--bino-space-md) + env(safe-area-inset-left, 0px));
      padding-bottom: calc(var(--bino-space-md) + env(safe-area-inset-bottom, 0px));
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-md);
      overflow-y: auto;
      overscroll-behavior: contain;
      height: 100%;
      font-family: var(--bino-font-sans);
      transition: width var(--bino-transition-normal),
        min-width var(--bino-transition-normal),
        transform var(--bino-transition-normal);
    }
    :host([mode="pinned"]:not([open])) {
      width: 0;
      min-width: 0;
      padding-left: 0;
      padding-right: 0;
      border-right: none;
      overflow: hidden;
    }
    :host([mode="drawer"]) {
      position: fixed;
      top: 0;
      bottom: 0;
      left: 0;
      box-sizing: border-box;
      width: min(320px, 85vw);
      min-width: 0;
      height: auto;
      z-index: var(--bino-z-dropdown);
      transform: translateX(-100%);
    }
    :host([mode="drawer"][open]) {
      transform: translateX(0);
      box-shadow: var(--bino-shadow-page);
    }
    :host([hidden]) {
      display: none;
    }
    h3 {
      margin: 0;
      font-size: var(--bino-font-size-sm);
      font-weight: 600;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      color: var(--bino-primary);
    }
    .sitemap {
      border-bottom: 1px solid var(--bino-border);
      padding-bottom: var(--bino-space-md);
      margin-bottom: var(--bino-space-sm);
    }
    .route-list {
      list-style: none;
      margin: var(--bino-space-sm) 0 0 0;
      padding: 0;
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-xs);
    }
    .route-list li a {
      display: flex;
      align-items: center;
      min-height: 44px;
      padding: var(--bino-space-sm) 0.75rem;
      border-radius: var(--bino-radius);
      text-decoration: none;
      color: var(--bino-text-muted);
      font-size: var(--bino-font-size-md);
      transition: background var(--bino-transition-fast);
      -webkit-tap-highlight-color: transparent;
    }
    .route-list li a:hover {
      background: var(--bino-surface-hover);
    }
    .route-list li.active a {
      background: var(--bino-surface-active);
      color: var(--bino-active-text);
      font-weight: 500;
    }
    .param-group {
      display: flex;
      flex-direction: column;
      gap: 0.375rem;
    }
    .param-group.missing {
      background: var(--bino-error-bg);
      border: 1px solid var(--bino-error-border);
      border-radius: var(--bino-radius);
      padding: 0.75rem;
      margin: -0.25rem;
    }
    .param-group.missing .param-label {
      color: var(--bino-error);
    }
    .param-label {
      font-size: var(--bino-font-size-base);
      font-weight: 500;
      color: var(--bino-text-muted);
    }
    .param-label .required {
      color: var(--bino-error);
      margin-left: 2px;
    }
    .param-desc {
      font-size: var(--bino-font-size-sm);
      color: var(--bino-text-secondary);
      margin: 0;
    }
    .param-options-failed,
    .param-error {
      color: var(--bino-error);
    }
    .param-input {
      padding: var(--bino-space-sm) 0.75rem;
      border: 1px solid var(--bino-border-light);
      border-radius: var(--bino-radius);
      font-size: var(--bino-font-size-md);
      font-family: inherit;
      transition: border-color var(--bino-transition-fast), box-shadow var(--bino-transition-fast);
    }
    .param-input:focus {
      outline: none;
      border-color: var(--bino-primary);
      box-shadow: 0 0 0 3px var(--bino-primary-ring);
    }
    .param-input.invalid {
      border-color: var(--bino-error);
    }
    .param-select {
      appearance: none;
      background-image: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='12' height='12' viewBox='0 0 12 12'%3E%3Cpath fill='%236b777d' d='M3 5l3 3 3-3'/%3E%3C/svg%3E");
      background-repeat: no-repeat;
      background-position: right 0.75rem center;
      padding-right: 2rem;
      cursor: pointer;
    }
    .param-checks {
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-xs);
    }
    .param-check {
      display: flex;
      align-items: center;
      gap: var(--bino-space-sm);
      min-height: 24px;
      font-size: var(--bino-font-size-md);
      overflow-wrap: anywhere;
      cursor: pointer;
    }
    .param-check input {
      flex: none;
      margin: 0;
      width: 1rem;
      height: 1rem;
      accent-color: var(--bino-primary);
    }
    .range-slider-container {
      display: flex;
      flex-direction: column;
      gap: var(--bino-space-sm);
    }
    .range-values {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: var(--bino-font-size-base);
      color: var(--bino-text-muted);
      font-weight: 500;
    }
    .range-value {
      background: var(--bino-surface-hover);
      padding: var(--bino-space-xs) var(--bino-space-sm);
      border-radius: 4px;
      min-width: 3rem;
      text-align: center;
    }
    .range-sep {
      color: var(--bino-text-secondary);
      font-size: var(--bino-font-size-md);
    }
    .range-fields {
      display: flex;
      align-items: center;
      gap: var(--bino-space-sm);
    }
    .range-fields .param-input {
      flex: 1;
      min-width: 0;
    }
    .dual-range {
      position: relative;
      height: 1.5rem;
    }
    .range-slider {
      position: absolute;
      width: 100%;
      height: 6px;
      top: 50%;
      transform: translateY(-50%);
      -webkit-appearance: none;
      appearance: none;
      background: transparent;
      pointer-events: none;
      padding: 0;
      border: none;
      margin: 0;
    }
    .range-min { z-index: 1; }
    .range-max { z-index: 2; }
    .range-slider::-webkit-slider-runnable-track {
      width: 100%;
      height: 6px;
      background: var(--bino-border);
      border-radius: 3px;
    }
    .range-slider::-webkit-slider-thumb {
      -webkit-appearance: none;
      appearance: none;
      width: 18px;
      height: 18px;
      background: var(--bino-surface);
      border: 2px solid var(--bino-primary);
      border-radius: 50%;
      cursor: pointer;
      pointer-events: auto;
      margin-top: -6px;
      box-shadow: var(--bino-shadow-header);
    }
    .range-slider::-moz-range-track {
      width: 100%;
      height: 6px;
      background: var(--bino-border);
      border-radius: 3px;
    }
    .range-slider::-moz-range-thumb {
      width: 14px;
      height: 14px;
      background: var(--bino-surface);
      border: 2px solid var(--bino-primary);
      border-radius: 50%;
      cursor: pointer;
      pointer-events: auto;
      box-shadow: var(--bino-shadow-header);
    }
    input[type="date"].param-input,
    input[type="datetime-local"].param-input {
      cursor: pointer;
    }
    input[type="number"].param-input {
      -moz-appearance: textfield;
    }
    input[type="number"].param-input::-webkit-outer-spin-button,
    input[type="number"].param-input::-webkit-inner-spin-button {
      -webkit-appearance: none;
      margin: 0;
    }
    .apply-btn {
      padding: 0.625rem var(--bino-space-md);
      background: var(--bino-accent);
      color: var(--bino-on-accent);
      border: 1px solid var(--bino-accent-strong);
      border-radius: var(--bino-radius);
      font-size: var(--bino-font-size-md);
      font-weight: 500;
      cursor: pointer;
      transition: background var(--bino-transition-fast);
    }
    .apply-btn:hover {
      background: var(--bino-accent-strong);
    }
    .apply-btn:disabled {
      background: var(--bino-gray-400);
      border-color: var(--bino-gray-400);
      cursor: not-allowed;
    }
    .read-at {
      margin: 0;
      font-size: var(--bino-font-size-sm);
      color: var(--bino-text-secondary);
    }
    @media (pointer: coarse) {
      .param-input,
      .param-select {
        /* 16px prevents the iOS focus auto-zoom */
        font-size: 16px;
        min-height: 44px;
      }
      .apply-btn,
      .param-check {
        min-height: 44px;
      }
      .range-slider::-webkit-slider-thumb {
        width: 24px;
        height: 24px;
        margin-top: -9px;
      }
      .range-slider::-moz-range-thumb {
        width: 20px;
        height: 20px;
      }
    }
    @media print {
      :host {
        display: none !important;
      }
    }
  `;constructor(){super(),this.routes={},this.queryParams=[],this.missingParams=[],this.invalidParams=[],this.currentPath="/",this.readAt="",this.mode="pinned",this.open=!0,this._loading=!1,this._errors=new Set,this._serverMissing=new Set,this._edits=new Map,this._query=""}focusFirst(){var e=this;this.updateComplete.then(function(){var t=e.renderRoot.querySelector(".route-list a, .param-input, .param-check input, .apply-btn");t&&t.focus()})}willUpdate(e){e.has("open")&&(this.inert=!this.open),e.has("missingParams")&&(this._errors=new Set(this.missingParams),this._serverMissing=new Set(this.missingParams))}updateConfig(e){e.routes!==void 0&&(this.routes=e.routes),e.queryParams!==void 0&&(this.queryParams=e.queryParams),e.missingParams!==void 0&&(this.missingParams=e.missingParams),e.invalidParams!==void 0&&(this.invalidParams=e.invalidParams),e.currentPath!==void 0&&(this.currentPath=e.currentPath),this.readAt=e.readAt||"",this._edits=new Map,this._query=window.location.search,this.renderRoot.querySelectorAll(".param-input").forEach(function(t){t.validity.badInput&&(t.value="")})}setLoading(e){this._loading=e}render(){var e=Object.keys(this.routes).sort(),t=e.length>0,r=this.queryParams.length>0;this.hidden=!t&&!r;var n=new URLSearchParams(this._query);return E`
      ${this.readAt?E`<p class="read-at">Data read on <time datetime=${this.readAt}>${new Date(this.readAt).toLocaleString("en-GB",{dateStyle:"medium",timeStyle:"short"})}</time></p>`:""}
      ${t?this._renderNavigation(e):""}
      ${r?this._renderParams(n):""}
    `}_renderNavigation(e){return E`
      <div class="sitemap">
        <h3>Navigation</h3>
        <ul class="route-list">
          ${e.map(t=>{var r=this.routes[t]||t,n=t===this.currentPath;return E`
              <li class=${n?"active":""}>
                <a href=${t} @click=${o=>this._onRouteClick(o,t)}>${r}</a>
              </li>
            `})}
        </ul>
      </div>
    `}_renderParams(e){return E`
      <h3>Parameters</h3>
      ${this.queryParams.map(t=>this._renderParamGroup(t,e))}
      <button type="button" class="apply-btn"
        ?disabled=${this._loading}
        @click=${this._onApply}>
        ${this._loading?"Loading...":"Apply"}
      </button>
    `}_renderParamGroup(e,t){var r=t.get(e.name),n=null;e.type==="number_range"&&(n=t.get(e.name+"_max")),r===""&&!e.allowEmpty&&(r=null),r===null&&e.default!==void 0&&e.default!==null&&(r=e.default),r=r||"",n=n||"";var o=this._errors.has(e.name),h=o&&this._serverMissing.has(e.name),m=h&&this.invalidParams.find(v=>v.name===e.name),d="param-"+e.name,A=[e.description?d+"-desc":"",e.optionsFailed?d+"-options":"",o?d+"-error":""].filter(Boolean).join(" "),g=E`${e.label||e.name}${e.required?E`<span class="required" aria-hidden="true">*</span>`:""}`;return E`
      <div class="param-group ${h?"missing":""}">
        ${e.multiple?E`<span class="param-label" id="${d}-label">${g}</span>`:E`<label class="param-label" for=${d}>${g}</label>`}
        ${e.description?E`<p class="param-desc" id="${d}-desc">${e.description}</p>`:""}
        ${e.optionsFailed?E`<p class="param-desc param-options-failed" id="${d}-options">Options could not be loaded.</p>`:""}
        ${e.multiple?this._buildChecks(e,t,A):this._buildInput(e,r,n,o,A,m)}
        <p class="param-desc param-error" id="${d}-error" ?hidden=${!o}>${m?m.reason:St}</p>
      </div>
    `}_buildChecks(e,t,r){var n="param-"+e.name,o=t.getAll(e.name),h=o.filter(Boolean);!h.length&&!(o.length&&e.allowEmpty)&&(h=(e.defaults||[]).filter(Boolean));var m=this._edits.get(e.name)??h,d=(e.options?.items||[]).filter(g=>g.value),A=[...new Set(h)].filter(g=>!d.some(v=>v.value===g)).map(g=>({value:g,label:g+(e.optionsFailed?"":" (not in the list)")}));return E`
      <div class="param-checks" id=${n} role="group" aria-labelledby="${n}-label" aria-describedby=${r||T}
        data-required=${e.required} data-param=${e.name} data-sent=${o.length>0}>
        ${A.concat(d).map(g=>E`
          <label class="param-check">
            <input type="checkbox" name=${e.name} value=${g.value} .checked=${M(m.includes(g.value))}
              data-param=${e.name} @keypress=${this._onKeypress} @change=${v=>this._onCheck(v,h)}>
            ${g.label||g.value}
          </label>
        `)}
        ${m.length?"":E`<p class="param-desc">No selection</p>`}
      </div>`}_buildInput(e,t,r,n,o,h){var m=e.type||"string",d=e.options||{},A=n?" invalid":"",g="param-"+e.name,v=n?"true":"false",f=o||T,b=e.required?"true":T,_=this._edits.get(e.name)??t;switch(m){case"number":return E`<input type="number"
          class="param-input${A}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${b} aria-invalid=${v} aria-describedby=${f}
          placeholder=${e.default!=null?String(e.default):""}
          min=${d.min??""} max=${d.max??""} step=${d.step??""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"number_range":{var x=e.label||e.name,C=this._edits.get(e.name+"_max")??r;if(d.min===void 0||d.max===void 0){var w=h&&h.value!==t,l=n&&!(w&&h.value===r);return E`
            <div class="range-fields">
              <input type="number" class="param-input${l?" invalid":""}"
                id=${g} aria-label="${x} minimum"
                name=${e.name} .value=${M(_)}
                data-required=${e.required} data-param=${e.name}
                aria-required=${b} aria-invalid=${l?"true":"false"} aria-describedby=${f}
                placeholder=${e.default??""}
                min=${d.min??""} max=${d.max??""} step=${d.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
              <span class="range-sep">to</span>
              <input type="number" class="param-input${w?" invalid":""}"
                id="${g}-max" aria-label="${x} maximum"
                name="${e.name}_max" .value=${M(C)}
                data-required="false" data-param=${e.name}
                aria-invalid=${w?"true":"false"} aria-describedby=${f}
                placeholder=${d.max??""}
                min=${d.min??""} max=${d.max??""} step=${d.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
            </div>`}var p=d.min,s=d.max,a=d.step!==void 0?d.step:1,c=(P,R)=>isNaN(parseFloat(P))?R:Math.min(Math.max(parseFloat(P),p),s),u=c(_,p),$=c(C,s);return E`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value">${u}</span>
              <span class="range-sep">\u2013</span>
              <span class="range-value">${$}</span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${A}"
                id=${g} aria-label="${x} minimum"
                name=${e.name}
                min=${p} max=${s} step=${a} .value=${M(String(u))}
                data-required=${e.required} data-param=${e.name}
                aria-invalid=${v} aria-describedby=${f}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${g}-max" aria-label="${x} maximum"
                name="${e.name}_max"
                min=${p} max=${s} step=${a} .value=${M(String($))}
                data-required="false" data-param=${e.name}
                aria-describedby=${f}
                @input=${this._onRangeInput}>
            </div>
          </div>`}case"select":{var y=d.items||[],S=t===""||y.some(P=>P.value===t);return E`
          <select class="param-input param-select${A}" id=${g}
            name=${e.name} data-required=${e.required} data-param=${e.name}
            aria-required=${b} aria-invalid=${v} aria-describedby=${f}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            <option value="" .selected=${M(_==="")}>${e.required?"Please choose":"-- Select --"}</option>
            ${S?"":E`<option value=${t} .selected=${M(_===t)}>${t}${e.optionsFailed?"":" (not in the list)"}</option>`}
            ${y.map(P=>E`
              <option value=${P.value} .selected=${M(_===P.value)}>
                ${P.label||P.value}
              </option>
            `)}
          </select>`}case"date":return E`<input type="date" class="param-input${A}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${b} aria-invalid=${v} aria-describedby=${f}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"date_time":return E`<input type="datetime-local" class="param-input${A}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${b} aria-invalid=${v} aria-describedby=${f}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;default:return E`<input type="text" class="param-input${A}" id=${g}
          name=${e.name} .value=${M(_)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${b} aria-invalid=${v} aria-describedby=${f}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`}}_onRouteClick(e,t){e.preventDefault(),this.dispatchEvent(new CustomEvent("bino-navigate",{detail:{path:t},bubbles:!0,composed:!0}))}_onKeypress(e){e.key==="Enter"&&this._onApply()}_onInputChange(e){var t=e.target.dataset.param;if(this._edits.set(e.target.name,e.target.value),this._serverMissing.has(t)){var r=new Set(this._serverMissing);r.delete(t),this._serverMissing=r}if(this._errors.has(t)){var n=new Set(this._errors);n.delete(t),this._errors=n}}_onCheck(e,t){var{name:r,value:n,checked:o}=e.target,h=(this._edits.get(r)??t).filter(m=>m!==n);this._onInputChange(e),this._edits.set(r,o?h.concat(n):h),this.requestUpdate()}_onRangeInput(e){var t=e.target.parentElement.querySelector(".range-min"),r=e.target.parentElement.querySelector(".range-max");parseFloat(t.value)>parseFloat(r.value)&&(e.target===t?t.value=r.value:r.value=t.value),this._onInputChange(e),this.requestUpdate()}_onApply(){var e=this.renderRoot.querySelectorAll(".param-input, .param-checks"),t=new URLSearchParams,r=m=>this.queryParams.some(d=>d.name===m&&d.allowEmpty),n=m=>this._edits.has(m),o=!0,h=new Set;e.forEach(function(m){if(m.matches(".param-checks")){var d=m.dataset.param,A=new Set(Array.from(m.querySelectorAll(":checked"),b=>b.value));A.forEach(b=>t.append(d,b)),!A.size&&m.dataset.required==="true"?(h.add(d),o=!1):!A.size&&r(d)&&(n(d)||m.dataset.sent==="true")&&t.set(d,"");return}var g=m.name,v=m.value.trim(),f=m.dataset.required==="true";f&&!v?(h.add(m.dataset.param),o=!1):v&&t.set(g,v)}),this._errors=h,o&&this.dispatchEvent(new CustomEvent("bino-apply-params",{detail:{params:t},bubbles:!0,composed:!0}))}};customElements.define("bino-control-panel",Ce);var q=window.__binoServeConfig||{},fe=q.routes||{},te=q.queryParams||[],j=q.missingParams||[],V=q.invalidParams||[],K=q.currentPath||"/",xt=q.currentURL||"/",Te=q.initialContextBase64||"";function me(){return window.location.pathname+window.location.search}var Me=class extends O{static properties={narrow:{type:Boolean,reflect:!0},sidebarOpen:{type:Boolean,reflect:!0,attribute:"sidebar-open"},chromeless:{type:Boolean,reflect:!0}};static styles=G`
    :host {
      display: flex;
      width: 100%;
      height: 100%;
    }
    #outlet {
      flex: 1;
      min-width: 0;
      overflow: auto;
      -webkit-overflow-scrolling: touch;
      overscroll-behavior: contain;
    }
    :host([narrow][sidebar-open]) #outlet {
      overflow: hidden;
    }
    #sidebar-toggle {
      position: fixed;
      top: calc(var(--bino-space-sm) + env(safe-area-inset-top, 0px));
      left: calc(var(--bino-space-sm) + env(safe-area-inset-left, 0px));
      width: 44px;
      height: 44px;
      z-index: var(--bino-z-modal);
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 0;
      border: 1px solid var(--bino-border);
      border-radius: var(--bino-radius);
      background: var(--bino-surface);
      color: var(--bino-text-muted);
      box-shadow: var(--bino-shadow-header);
      cursor: pointer;
      -webkit-tap-highlight-color: transparent;
    }
    #sidebar-toggle:hover {
      background: var(--bino-surface-hover);
    }
    :host([chromeless]) #sidebar-toggle {
      display: none;
    }
    #scrim {
      position: fixed;
      inset: 0;
      background: var(--bino-scrim);
      z-index: var(--bino-z-panel);
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-normal);
    }
    :host([narrow][sidebar-open]) #scrim {
      opacity: 1;
      pointer-events: auto;
    }
    @media print {
      #sidebar-toggle,
      #scrim {
        display: none !important;
      }
    }
  `;constructor(){super(),this.narrow=!1,this.sidebarOpen=!0,this.chromeless=!1}render(){return E`
      <bino-control-panel id="panel"></bino-control-panel>
      <div id="outlet"><slot></slot></div>
      <div id="scrim" @click=${this._closeSidebar}></div>
      <button id="sidebar-toggle" type="button"
        aria-controls="panel"
        aria-expanded=${this.sidebarOpen?"true":"false"}
        aria-label=${this.sidebarOpen?"Close sidebar":"Open sidebar"}
        @click=${this._toggleSidebar}>
        ${this.sidebarOpen?E`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M5 5l10 10M15 5L5 15" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`:E`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M3.5 5.5h13M3.5 10h13M3.5 14.5h13" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`}
      </button>
    `}firstUpdated(){this._controlPanel=this.renderRoot.querySelector("bino-control-panel"),this._outlet=this.renderRoot.getElementById("outlet"),this._fit=rt(this._outlet),this._shownURL=me(),this._controlPanel&&this._controlPanel.updateConfig({routes:fe,queryParams:te,missingParams:j,invalidParams:V,currentPath:K,readAt:q.readAt}),this._syncChrome(),this._mq=window.matchMedia("(min-width: 1024px)"),this._mq.addEventListener("change",this._syncMode.bind(this)),this._syncMode(),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-apply-params",this._onApplyParams.bind(this)),this.addEventListener("bino-navigate",this._onNavigate.bind(this)),this._initContent()}_syncMode(){var e=this._mq.matches;this.narrow=!e,this.sidebarOpen=e,this._controlPanel&&(this._controlPanel.mode=e?"pinned":"drawer",this._controlPanel.open=this.sidebarOpen)}_syncChrome(){this.chromeless=Object.keys(fe).length===0&&te.length===0}_toggleSidebar(){this.sidebarOpen=!this.sidebarOpen,this._controlPanel&&(this._controlPanel.open=this.sidebarOpen,this.narrow&&this.sidebarOpen&&this._controlPanel.focusFirst())}_closeSidebar(){if(this.sidebarOpen){this.sidebarOpen=!1,this._controlPanel&&(this._controlPanel.open=!1);var e=this.renderRoot.getElementById("sidebar-toggle");e&&e.focus()}}_onKeydown(e){e.key==="Escape"&&this.narrow&&this.sidebarOpen&&this._closeSidebar()}_initContent(){if(q.error){this._showPageError(q.error);return}if(j&&j.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}var e=this;Promise.resolve().then(()=>(Pe(),tt)).then(function(t){t.waitForEngine().then(function(){e._injectInitialContent()})})}_injectInitialContent(){if(Te){var e=ue(Te),t=new DOMParser;Ee(e,t),Te=null,this._fit.rebind()}}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),ce(E`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){var e=document.querySelector("bn-context");e&&e.remove(),this._removeBanners()}_showMissingParamsMessage(){this._clearPage();var e=V.length===0?"Required parameters missing":V.length===1?"This value cannot be used":"These values cannot be used";this._addBanner(E`
      <strong>${e}</strong>
      ${V.map(function(t){var r=te.find(function(n){return n.name===t.name});return E`<p>${r.label||r.name}: "${t.value}" is not allowed. ${t.reason}</p>`})}
      ${j.length>V.length?E`<p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(E`
      ${e.status===404?E`<strong>Page not found</strong><p>There is no page at this address. Choose a page in the menu.</p>`:E`<strong>This page could not be loaded</strong><p>Something went wrong on the server. Try again later.</p>`}
      <p>Error ID: ${e.id}. Please add it when you report this problem.</p>`)}_onApplyParams(e){this.narrow&&this._closeSidebar();var t=e.detail.params,r=K,n=t.toString();n&&(r+="?"+n),this._navigateTo(r)}_onNavigate(e){this.narrow&&this._closeSidebar();var t=e.detail.path;this._navigateTo(t)}_navigateTo(e){if(q.error){window.location.assign(e);return}this._loadContent(e,!0)}_loadContent(e,t){var r=this,n=this._loadSeq=(this._loadSeq||0)+1;t||(this._urlAhead=!0);var o=document.querySelector("bn-context");o&&(o.style.opacity="0.5"),this._controlPanel&&this._controlPanel.setLoading(!0);var h=new DOMParser;function m(d){return fetch(e,{headers:{"X-Requested-With":"bino-serve"}}).then(function(A){var g=A.headers.get("Retry-After");return d&&A.status===503&&g&&g<=30?new Promise(function(v){setTimeout(v,g*1e3)}).then(function(){return n===r._loadSeq?m(!1):null}):A.text().then(function(v){return{response:A,text:v}})})}m(!0).catch(function(){throw new Error("The server did not answer.")}).then(function(d){if(n===r._loadSeq){var A=h.parseFromString(d.text,"text/html"),g=A.getElementById("bino-serve-config");if(!g)throw new Error(d.response.ok?"The answer is no page of this report.":"The server answered with HTTP "+d.response.status+".");var v=g.textContent,f=v.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/),b={};if(f&&f[1])try{b=JSON.parse(f[1])}catch(u){console.error("bino: failed to parse config",u)}var _=b.missingParams||[],x=b.queryParams||[],C=b.currentPath||K,w=b.initialContextBase64||"";j=_,V=b.invalidParams||[],(!b.error||C!==K)&&(te=x),K=C;var l=document.querySelector("bn-context");if(w){var p=ue(w),s=h.parseFromString(p,"text/html"),a=s.querySelector("bn-context");a&&(l?l.replaceWith(a):r.appendChild(a),r._removeBanners(),r._fit.rebind(),r._outlet.scrollTop=0)}else b.error?r._showPageError(b.error):j.length>0&&r._showMissingParamsMessage();t&&history.pushState(null,"",e);var c=A.querySelector("title");c&&(document.title=c.textContent),r._controlPanel&&(r._controlPanel.updateConfig({routes:fe,queryParams:te,missingParams:j,invalidParams:V,currentPath:K,readAt:b.readAt}),r._controlPanel.setLoading(!1)),r._syncChrome(),r._shownURL=me(),r._urlAhead=!1}}).catch(function(d){if(n===r._loadSeq){if(console.error("bino: navigation failed",d),r._controlPanel&&r._controlPanel.setLoading(!1),t&&!r._urlAhead){o&&(o.style.opacity="1"),r._showLoadError(d.message,!0);return}r._showLoadError(d.message),r._urlAhead=!1}})}_showLoadError(e,t){this._loadError&&this._loadError.remove(),t||(this._clearPage(),this._controlPanel&&(this._controlPanel.readAt=""),this._shownURL=null,document.title="The page could not be loaded");var r=this.querySelector("bn-context, .bino-missing-params-banner");this._loadError=this._addBanner(E`
      <strong>The page could not be loaded</strong>
      <p>${e} Try again, or reload this page.</p>
      ${r?E`<p>The page below has not changed.</p>`:""}`)}};customElements.define("bino-serve-shell",Me);document.addEventListener("click",function(i){var e=i.target.closest("a[href]");if(e){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var r=new URL(t,window.location.origin),n=r.pathname;if(fe.hasOwnProperty(n)){i.preventDefault();var o=document.querySelector("bino-serve-shell");o&&o._navigateTo(n+r.search)}}}});window.addEventListener("popstate",function(){var i=document.querySelector("bino-serve-shell");i&&(i._urlAhead||i._shownURL!==me())&&i._loadContent(me(),!1)});q.error||history.replaceState(null,"",xt+window.location.hash);
/*! Bundled license information:

@lit/reactive-element/css-tag.js:
  (**
   * @license
   * Copyright 2019 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

@lit/reactive-element/reactive-element.js:
lit-html/lit-html.js:
lit-element/lit-element.js:
lit-html/directive.js:
  (**
   * @license
   * Copyright 2017 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/is-server.js:
  (**
   * @license
   * Copyright 2022 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)

lit-html/directive-helpers.js:
lit-html/directives/live.js:
  (**
   * @license
   * Copyright 2020 Google LLC
   * SPDX-License-Identifier: BSD-3-Clause
   *)
*/
