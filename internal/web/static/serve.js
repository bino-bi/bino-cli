var at=Object.defineProperty;var Re=(i,e,t)=>()=>{if(t)throw t[0];try{return i&&(e=i(i=0)),e}catch(r){throw t=[r],r}};var ot=(i,e)=>{for(var t in e)at(i,t,{get:e[t],enumerable:!0})};var Xe,Qe=Re(()=>{Xe=(function(){"use strict";let i=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:i,afterNodeAdded:i,beforeNodeMorphed:i,afterNodeMorphed:i,beforeNodeRemoved:i,afterNodeRemoved:i,beforeAttributeUpdated:i},head:{style:"merge",shouldPreserve:f=>f.getAttribute("im-preserve")==="true",shouldReAppend:f=>f.getAttribute("im-re-append")==="true",shouldRemove:i,afterHeadMorphed:i},restoreFocus:!0};function t(f,g,_={}){f=w(f);let x=b(g),E=A(f,x,_),y=n(E,()=>v(E,f,x,l=>l.morphStyle==="innerHTML"?(o(l,f,x),Array.from(f.childNodes)):r(l,f,x)));return E.pantry.remove(),y}function r(f,g,_){let x=b(g);return o(f,x,_,g,g.nextSibling),Array.from(x.childNodes)}function n(f,g){if(!f.config.restoreFocus)return g();let _=document.activeElement;if(!(_ instanceof HTMLInputElement||_ instanceof HTMLTextAreaElement))return g();let{id:x,selectionStart:E,selectionEnd:y}=_,l=g();return x&&x!==document.activeElement?.getAttribute("id")&&(_=f.target.querySelector(`[id="${x}"]`),_?.focus()),_&&!_.selectionEnd&&y&&_.setSelectionRange(E,y),l}let o=(function(){function f(a,s,d,h=null,m=null){s instanceof HTMLTemplateElement&&d instanceof HTMLTemplateElement&&(s=s.content,d=d.content),h||=s.firstChild;for(let $ of d.childNodes){if(h&&h!=m){let C=_(a,$,h,m);if(C){C!==h&&E(a,h,C),c(C,$,a),h=C.nextSibling;continue}}if($ instanceof Element){let C=$.getAttribute("id");if(a.persistentIds.has(C)){let O=y(s,C,h,a);c(O,$,a),h=O.nextSibling;continue}}let S=g(s,$,h,a);S&&(h=S.nextSibling)}for(;h&&h!=m;){let $=h;h=h.nextSibling,x(a,$)}}function g(a,s,d,h){if(h.callbacks.beforeNodeAdded(s)===!1)return null;if(h.idMap.has(s)){let m=document.createElement(s.tagName);return a.insertBefore(m,d),c(m,s,h),h.callbacks.afterNodeAdded(m),m}else{let m=document.importNode(s,!0);return a.insertBefore(m,d),h.callbacks.afterNodeAdded(m),m}}let _=(function(){function a(h,m,$,S){let C=null,O=m.nextSibling,ke=0,q=$;for(;q&&q!=S;){if(d(q,m)){if(s(h,q,m))return q;C===null&&(h.idMap.has(q)||(C=q))}if(C===null&&O&&d(q,O)&&(ke++,O=O.nextSibling,ke>=2&&(C=void 0)),h.activeElementAndParents.includes(q))break;q=q.nextSibling}return C||null}function s(h,m,$){let S=h.idMap.get(m),C=h.idMap.get($);if(!C||!S)return!1;for(let O of S)if(C.has(O))return!0;return!1}function d(h,m){let $=h,S=m;return $.nodeType===S.nodeType&&$.tagName===S.tagName&&(!$.getAttribute?.("id")||$.getAttribute?.("id")===S.getAttribute?.("id"))}return a})();function x(a,s){if(a.idMap.has(s))p(a.pantry,s,null);else{if(a.callbacks.beforeNodeRemoved(s)===!1)return;s.parentNode?.removeChild(s),a.callbacks.afterNodeRemoved(s)}}function E(a,s,d){let h=s;for(;h&&h!==d;){let m=h;h=h.nextSibling,x(a,m)}return h}function y(a,s,d,h){let m=h.target.getAttribute?.("id")===s&&h.target||h.target.querySelector(`[id="${s}"]`)||h.pantry.querySelector(`[id="${s}"]`);return l(m,h),p(a,m,d),m}function l(a,s){let d=a.getAttribute("id");for(;a=a.parentNode;){let h=s.idMap.get(a);h&&(h.delete(d),h.size||s.idMap.delete(a))}}function p(a,s,d){if(a.moveBefore)try{a.moveBefore(s,d)}catch{a.insertBefore(s,d)}else a.insertBefore(s,d)}return f})(),c=(function(){function f(l,p,a){return a.ignoreActive&&l===document.activeElement?null:(a.callbacks.beforeNodeMorphed(l,p)===!1||(l instanceof HTMLHeadElement&&a.head.ignore||(l instanceof HTMLHeadElement&&a.head.style!=="morph"?u(l,p,a):(g(l,p,a),y(l,a)||o(a,l,p))),a.callbacks.afterNodeMorphed(l,p)),l)}function g(l,p,a){let s=p.nodeType;if(s===1){let d=l,h=p,m=d.attributes,$=h.attributes;for(let S of $)E(S.name,d,"update",a)||d.getAttribute(S.name)!==S.value&&d.setAttribute(S.name,S.value);for(let S=m.length-1;0<=S;S--){let C=m[S];if(C&&!h.hasAttribute(C.name)){if(E(C.name,d,"remove",a))continue;d.removeAttribute(C.name)}}y(d,a)||_(d,h,a)}(s===8||s===3)&&l.nodeValue!==p.nodeValue&&(l.nodeValue=p.nodeValue)}function _(l,p,a){if(l instanceof HTMLInputElement&&p instanceof HTMLInputElement&&p.type!=="file"){let s=p.value,d=l.value;x(l,p,"checked",a),x(l,p,"disabled",a),p.hasAttribute("value")?d!==s&&(E("value",l,"update",a)||(l.setAttribute("value",s),l.value=s)):E("value",l,"remove",a)||(l.value="",l.removeAttribute("value"))}else if(l instanceof HTMLOptionElement&&p instanceof HTMLOptionElement)x(l,p,"selected",a);else if(l instanceof HTMLTextAreaElement&&p instanceof HTMLTextAreaElement){let s=p.value,d=l.value;if(E("value",l,"update",a))return;s!==d&&(l.value=s),l.firstChild&&l.firstChild.nodeValue!==s&&(l.firstChild.nodeValue=s)}}function x(l,p,a,s){let d=p[a],h=l[a];if(d!==h){let m=E(a,l,"update",s);m||(l[a]=p[a]),d?m||l.setAttribute(a,""):E(a,l,"remove",s)||l.removeAttribute(a)}}function E(l,p,a,s){return l==="value"&&s.ignoreActiveValue&&p===document.activeElement?!0:s.callbacks.beforeAttributeUpdated(l,p,a)===!1}function y(l,p){return!!p.ignoreActiveValue&&l===document.activeElement&&l!==document.body}return f})();function v(f,g,_,x){if(f.head.block){let E=g.querySelector("head"),y=_.querySelector("head");if(E&&y){let l=u(E,y,f);return Promise.all(l).then(()=>{let p=Object.assign(f,{head:{block:!1,ignore:!0}});return x(p)})}}return x(f)}function u(f,g,_){let x=[],E=[],y=[],l=[],p=new Map;for(let s of g.children)p.set(s.outerHTML,s);for(let s of f.children){let d=p.has(s.outerHTML),h=_.head.shouldReAppend(s),m=_.head.shouldPreserve(s);d||m?h?E.push(s):(p.delete(s.outerHTML),y.push(s)):_.head.style==="append"?h&&(E.push(s),l.push(s)):_.head.shouldRemove(s)!==!1&&E.push(s)}l.push(...p.values());let a=[];for(let s of l){let d=document.createRange().createContextualFragment(s.outerHTML).firstChild;if(_.callbacks.beforeNodeAdded(d)!==!1){if("href"in d&&d.href||"src"in d&&d.src){let h,m=new Promise(function($){h=$});d.addEventListener("load",function(){h()}),a.push(m)}f.appendChild(d),_.callbacks.afterNodeAdded(d),x.push(d)}}for(let s of E)_.callbacks.beforeNodeRemoved(s)!==!1&&(f.removeChild(s),_.callbacks.afterNodeRemoved(s));return _.head.afterHeadMorphed(f,{added:x,kept:y,removed:E}),a}let A=(function(){function f(a,s,d){let{persistentIds:h,idMap:m}=l(a,s),$=g(d),S=$.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(S))throw`Do not understand how to morph style ${S}`;return{target:a,newContent:s,config:$,morphStyle:S,ignoreActive:$.ignoreActive,ignoreActiveValue:$.ignoreActiveValue,restoreFocus:$.restoreFocus,idMap:m,persistentIds:h,pantry:_(),activeElementAndParents:x(a),callbacks:$.callbacks,head:$.head}}function g(a){let s=Object.assign({},e);return Object.assign(s,a),s.callbacks=Object.assign({},e.callbacks,a.callbacks),s.head=Object.assign({},e.head,a.head),s}function _(){let a=document.createElement("div");return a.hidden=!0,document.body.insertAdjacentElement("afterend",a),a}function x(a){let s=[],d=document.activeElement;if(d?.tagName!=="BODY"&&a.contains(d))for(;d&&(s.push(d),d!==a);)d=d.parentElement;return s}function E(a){let s=Array.from(a.querySelectorAll("[id]"));return a.getAttribute?.("id")&&s.push(a),s}function y(a,s,d,h){for(let m of h){let $=m.getAttribute("id");if(s.has($)){let S=m;for(;S;){let C=a.get(S);if(C==null&&(C=new Set,a.set(S,C)),C.add($),S===d)break;S=S.parentElement}}}}function l(a,s){let d=E(a),h=E(s),m=p(d,h),$=new Map;y($,m,a,d);let S=s.__idiomorphRoot||s;return y($,m,S,h),{persistentIds:m,idMap:$}}function p(a,s){let d=new Set,h=new Map;for(let{id:$,tagName:S}of a)h.has($)?d.add($):h.set($,S);let m=new Set;for(let{id:$,tagName:S}of s)m.has($)?d.add($):h.get($)===S&&m.add($);for(let $ of d)m.delete($);return m}return f})(),{normalizeElement:w,normalizeParent:b}=(function(){let f=new WeakSet;function g(y){return y instanceof Document?y.documentElement:y}function _(y){if(y==null)return document.createElement("div");if(typeof y=="string")return _(E(y));if(f.has(y))return y;if(y instanceof Node){if(y.parentNode)return new x(y);{let l=document.createElement("div");return l.append(y),l}}else{let l=document.createElement("div");for(let p of[...y])l.append(p);return l}}class x{constructor(l){this.originalNode=l,this.realParentNode=l.parentNode,this.previousSibling=l.previousSibling,this.nextSibling=l.nextSibling}get childNodes(){let l=[],p=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;p&&p!=this.nextSibling;)l.push(p),p=p.nextSibling;return l}querySelectorAll(l){return this.childNodes.reduce((p,a)=>{if(a instanceof Element){a.matches(l)&&p.push(a);let s=a.querySelectorAll(l);for(let d=0;d<s.length;d++)p.push(s[d])}return p},[])}insertBefore(l,p){return this.realParentNode.insertBefore(l,p)}moveBefore(l,p){return this.realParentNode.moveBefore(l,p)}get __idiomorphRoot(){return this.originalNode}}function E(y){let l=new DOMParser,p=y.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(p.match(/<\/html>/)||p.match(/<\/head>/)||p.match(/<\/body>/)){let a=l.parseFromString(y,"text/html");if(p.match(/<\/html>/))return f.add(a),a;{let s=a.firstChild;return s&&f.add(s),s}}else{let s=l.parseFromString("<body><template>"+y+"</template></body>","text/html").body.querySelector("template").content;return f.add(s),s}}return{normalizeElement:g,normalizeParent:_}})();return{morph:t,defaults:e}})()});var tt={};ot(tt,{appBase:()=>et,decodeBase64:()=>ue,escapeHtml:()=>$t,normalizePath:()=>Ze,swapContext:()=>Ee,viewPath:()=>_t,waitForEngine:()=>yt});function ue(i){if(!i)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(i),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function $t(i){var e=document.createElement("div");return e.textContent=i,e.innerHTML}function Ze(i){return i?i.charAt(0)==="/"?i:"/"+i:"/"}function et(){var i=document.querySelector("base");if(!i||!i.href)return"";var e=new URL(i.href,window.location.href).pathname;return e==="/"?"":e.replace(/\/+$/,"")}function _t(){var i=et(),e=window.location.pathname||"/";return i&&(e===i||e.indexOf(i+"/")===0)&&(e=e.slice(i.length)),Ze(e)}function yt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Ee(i,e){if(!i)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(i,"text/html"),r=t.querySelector("bn-context"),n=document.querySelector("bn-context");return r?n?(At(n,r),Xe.morph(n,r.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(o,c,v){if(o==="class"&&c.tagName&&c.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function At(i,e){for(var t=0;t<e.attributes.length;t++){var r=e.attributes[t];r.name!=="class"&&i.getAttribute(r.name)!==r.value&&i.setAttribute(r.name,r.value)}for(var n=i.attributes.length-1;n>=0;n--){var o=i.attributes[n].name;o!=="class"&&(e.hasAttribute(o)||i.removeAttribute(o))}}var Pe=Re(()=>{Qe()});var re=globalThis,ie=re.ShadowRoot&&(re.ShadyCSS===void 0||re.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,ve=Symbol(),qe=new WeakMap,K=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==ve)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(ie&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=qe.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&qe.set(t,e))}return e}toString(){return this.cssText}},Le=i=>new K(typeof i=="string"?i:i+"",void 0,ve),Y=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,n,o)=>r+(c=>{if(c._$cssResult$===!0)return c.cssText;if(typeof c=="number")return c;throw Error("Value passed to 'css' function must be a 'css' function result: "+c+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+i[o+1],i[0]);return new K(t,i,ve)},Oe=(i,e)=>{if(ie)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),n=re.litNonce;n!==void 0&&r.setAttribute("nonce",n),r.textContent=t.cssText,i.appendChild(r)}},ge=ie?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return Le(t)})(i):i;var{is:lt,defineProperty:dt,getOwnPropertyDescriptor:ht,getOwnPropertyNames:ct,getOwnPropertySymbols:ut,getPrototypeOf:pt}=Object,ne=globalThis,He=ne.trustedTypes,ft=He?He.emptyScript:"",mt=ne.reactiveElementPolyfillSupport,G=(i,e)=>i,be={toAttribute(i,e){switch(e){case Boolean:i=i?ft:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},Ue=(i,e)=>!lt(i,e),Be={attribute:!0,type:String,converter:be,reflect:!1,useDefault:!1,hasChanged:Ue};Symbol.metadata??=Symbol("metadata"),ne.litPropertyMetadata??=new WeakMap;var H=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Be){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),n=this.getPropertyDescriptor(e,r,t);n!==void 0&&dt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,r){let{get:n,set:o}=ht(this.prototype,e)??{get(){return this[t]},set(c){this[t]=c}};return{get:n,set(c){let v=n?.call(this);o?.call(this,c),this.requestUpdate(e,v,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Be}static _$Ei(){if(this.hasOwnProperty(G("elementProperties")))return;let e=pt(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(G("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(G("properties"))){let t=this.properties,r=[...ct(t),...ut(t)];for(let n of r)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,n]of t)this.elementProperties.set(r,n)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let n=this._$Eu(t,r);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let n of r)t.unshift(ge(n))}else e!==void 0&&t.push(ge(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Oe(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,r);if(n!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:be).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(n):this.setAttribute(n,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,n=r._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let o=r.getPropertyOptions(n),c=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:be;this._$Em=n;let v=c.fromAttribute(t,o.type);this[n]=v??this._$Ej?.get(n)??v,this._$Em=null}}requestUpdate(e,t,r,n=!1,o){if(e!==void 0){let c=this.constructor;if(n===!1&&(o=this[e]),r??=c.getPropertyOptions(e),!((r.hasChanged??Ue)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(c._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:n,wrapped:o},c){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,c??t??this[e]),o!==!0||c!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,o]of this._$Ep)this[n]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[n,o]of r){let{wrapped:c}=o,v=this[n];c!==!0||this._$AL.has(n)||v===void 0||this.C(n,void 0,o,v)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};H.elementStyles=[],H.shadowRootOptions={mode:"open"},H[G("elementProperties")]=new Map,H[G("finalized")]=new Map,mt?.({ReactiveElement:H}),(ne.reactiveElementVersions??=[]).push("2.1.2");var _e=globalThis,Ne=i=>i,se=_e.trustedTypes,Ie=se?se.createPolicy("lit-html",{createHTML:i=>i}):void 0,ye="$lit$",B=`lit$${Math.random().toFixed(9).slice(2)}$`,Ae="?"+B,vt=`<${Ae}>`,I=document,X=()=>I.createComment(""),Q=i=>i===null||typeof i!="object"&&typeof i!="function",we=Array.isArray,We=i=>we(i)||typeof i?.[Symbol.iterator]=="function",$e=`[ 	
\f\r]`,J=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,ze=/-->/g,De=/>/g,U=RegExp(`>|${$e}(?:([^\\s"'>=/]+)(${$e}*=${$e}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),je=/'/g,Fe=/"/g,Ke=/^(?:script|style|textarea|title)$/i,Se=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),P=Se(1),kt=Se(2),Rt=Se(3),T=Symbol.for("lit-noChange"),M=Symbol.for("lit-nothing"),Ve=new WeakMap,N=I.createTreeWalker(I,129);function Ye(i,e){if(!we(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return Ie!==void 0?Ie.createHTML(e):e}var Ge=(i,e)=>{let t=i.length-1,r=[],n,o=e===2?"<svg>":e===3?"<math>":"",c=J;for(let v=0;v<t;v++){let u=i[v],A,w,b=-1,f=0;for(;f<u.length&&(c.lastIndex=f,w=c.exec(u),w!==null);)f=c.lastIndex,c===J?w[1]==="!--"?c=ze:w[1]!==void 0?c=De:w[2]!==void 0?(Ke.test(w[2])&&(n=RegExp("</"+w[2],"g")),c=U):w[3]!==void 0&&(c=U):c===U?w[0]===">"?(c=n??J,b=-1):w[1]===void 0?b=-2:(b=c.lastIndex-w[2].length,A=w[1],c=w[3]===void 0?U:w[3]==='"'?Fe:je):c===Fe||c===je?c=U:c===ze||c===De?c=J:(c=U,n=void 0);let g=c===U&&i[v+1].startsWith("/>")?" ":"";o+=c===J?u+vt:b>=0?(r.push(A),u.slice(0,b)+ye+u.slice(b)+B+g):u+B+(b===-2?v:g)}return[Ye(i,o+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},Z=class i{constructor({strings:e,_$litType$:t},r){let n;this.parts=[];let o=0,c=0,v=e.length-1,u=this.parts,[A,w]=Ge(e,t);if(this.el=i.createElement(A,r),N.currentNode=this.el.content,t===2||t===3){let b=this.el.content.firstChild;b.replaceWith(...b.childNodes)}for(;(n=N.nextNode())!==null&&u.length<v;){if(n.nodeType===1){if(n.hasAttributes())for(let b of n.getAttributeNames())if(b.endsWith(ye)){let f=w[c++],g=n.getAttribute(b).split(B),_=/([.?@])?(.*)/.exec(f);u.push({type:1,index:o,name:_[2],strings:g,ctor:_[1]==="."?oe:_[1]==="?"?le:_[1]==="@"?de:D}),n.removeAttribute(b)}else b.startsWith(B)&&(u.push({type:6,index:o}),n.removeAttribute(b));if(Ke.test(n.tagName)){let b=n.textContent.split(B),f=b.length-1;if(f>0){n.textContent=se?se.emptyScript:"";for(let g=0;g<f;g++)n.append(b[g],X()),N.nextNode(),u.push({type:2,index:++o});n.append(b[f],X())}}}else if(n.nodeType===8)if(n.data===Ae)u.push({type:2,index:o});else{let b=-1;for(;(b=n.data.indexOf(B,b+1))!==-1;)u.push({type:7,index:o}),b+=B.length-1}o++}}static createElement(e,t){let r=I.createElement("template");return r.innerHTML=e,r}};function z(i,e,t=i,r){if(e===T)return e;let n=r!==void 0?t._$Co?.[r]:t._$Cl,o=Q(e)?void 0:e._$litDirective$;return n?.constructor!==o&&(n?._$AO?.(!1),o===void 0?n=void 0:(n=new o(i),n._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=n:t._$Cl=n),n!==void 0&&(e=z(i,n._$AS(i,e.values),n,r)),e}var ae=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,n=(e?.creationScope??I).importNode(t,!0);N.currentNode=n;let o=N.nextNode(),c=0,v=0,u=r[0];for(;u!==void 0;){if(c===u.index){let A;u.type===2?A=new W(o,o.nextSibling,this,e):u.type===1?A=new u.ctor(o,u.name,u.strings,this,e):u.type===6&&(A=new he(o,this,e)),this._$AV.push(A),u=r[++v]}c!==u?.index&&(o=N.nextNode(),c++)}return N.currentNode=I,n}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},W=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,n){this.type=2,this._$AH=M,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=z(this,e,t),Q(e)?e===M||e==null||e===""?(this._$AH!==M&&this._$AR(),this._$AH=M):e!==this._$AH&&e!==T&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):We(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==M&&Q(this._$AH)?this._$AA.nextSibling.data=e:this.T(I.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,n=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=Z.createElement(Ye(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===n)this._$AH.p(t);else{let o=new ae(n,this),c=o.u(this.options);o.p(t),this.T(c),this._$AH=o}}_$AC(e){let t=Ve.get(e.strings);return t===void 0&&Ve.set(e.strings,t=new Z(e)),t}k(e){we(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,n=0;for(let o of e)n===t.length?t.push(r=new i(this.O(X()),this.O(X()),this,this.options)):r=t[n],r._$AI(o),n++;n<t.length&&(this._$AR(r&&r._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=Ne(e).nextSibling;Ne(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},D=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,n,o){this.type=1,this._$AH=M,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=M}_$AI(e,t=this,r,n){let o=this.strings,c=!1;if(o===void 0)e=z(this,e,t,0),c=!Q(e)||e!==this._$AH&&e!==T,c&&(this._$AH=e);else{let v=e,u,A;for(e=o[0],u=0;u<o.length-1;u++)A=z(this,v[r+u],t,u),A===T&&(A=this._$AH[u]),c||=!Q(A)||A!==this._$AH[u],A===M?e=M:e!==M&&(e+=(A??"")+o[u+1]),this._$AH[u]=A}c&&!n&&this.j(e)}j(e){e===M?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},oe=class extends D{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===M?void 0:e}},le=class extends D{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==M)}},de=class extends D{constructor(e,t,r,n,o){super(e,t,r,n,o),this.type=5}_$AI(e,t=this){if((e=z(this,e,t,0)??M)===T)return;let r=this._$AH,n=e===M&&r!==M||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==M&&(r===M||n);n&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},he=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){z(this,e)}},Je={M:ye,P:B,A:Ae,C:1,L:Ge,R:ae,D:We,V:z,I:W,H:D,N:le,U:de,B:oe,F:he},gt=_e.litHtmlPolyfillSupport;gt?.(Z,W),(_e.litHtmlVersions??=[]).push("3.3.2");var ce=(i,e,t)=>{let r=t?.renderBefore??e,n=r._$litPart$;if(n===void 0){let o=t?.renderBefore??null;r._$litPart$=n=new W(e.insertBefore(X(),o),o,void 0,t??{})}return n._$AI(i),n};var xe=globalThis,L=class extends H{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=ce(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return T}};L._$litElement$=!0,L.finalized=!0,xe.litElementHydrateSupport?.({LitElement:L});var bt=xe.litElementPolyfillSupport;bt?.({LitElement:L});(xe.litElementVersions??=[]).push("4.2.2");Pe();function rt(i){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,r()},0))}function r(){var v=document.querySelector("bn-context");if(v){var u=getComputedStyle(v),A=v.clientWidth-parseFloat(u.paddingLeft)-parseFloat(u.paddingRight);if(!(A<=0)){var w=v.querySelectorAll(":scope > bn-layout-page");w.forEach(function(b){var f=b.offsetWidth,g=b.offsetHeight;if(!(f<=0)){var _=Math.min(1,A/f);b.style.setProperty("--bino-fit-scale",String(_)),b.style.setProperty("--bino-fit-w",f+"px"),b.style.setProperty("--bino-fit-h",g+"px");var x=Math.min(w[0].offsetWidth/f,w[0].offsetHeight/g);b.style.setProperty("--bino-print-zoom",String(x<1?x*.99:1))}})}}}var n=new ResizeObserver(t);n.observe(i);var o=new ResizeObserver(t);function c(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(v){o.observe(v)}),t()}return{rebind:c,schedule:t}}var j={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},it=i=>(...e)=>({_$litDirective$:i,values:e}),pe=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:Jt}=Je;var nt=i=>i.strings===void 0;var wt={},st=(i,e=wt)=>i._$AH=e;var k=it(class extends pe{constructor(i){if(super(i),i.type!==j.PROPERTY&&i.type!==j.ATTRIBUTE&&i.type!==j.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!nt(i))throw Error("`live` bindings can only contain a single expression")}render(i){return i}update(i,[e]){if(e===T||e===M)return e;let t=i.element,r=i.name;if(i.type===j.PROPERTY){if(e===t[r])return T}else if(i.type===j.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(r))return T}else if(i.type===j.ATTRIBUTE&&t.getAttribute(r)===e+"")return T;return st(i),e}});var St="Enter a valid value.",Ce=class extends L{static properties={routes:{type:Object},queryParams:{type:Array},missingParams:{type:Array},invalidParams:{type:Array},currentPath:{type:String,attribute:"current-path"},readAt:{type:String},mode:{type:String,reflect:!0},open:{type:Boolean,reflect:!0},_loading:{state:!0},_errors:{state:!0},_serverMissing:{state:!0}};static styles=Y`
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
      .apply-btn {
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
  `;constructor(){super(),this.routes={},this.queryParams=[],this.missingParams=[],this.invalidParams=[],this.currentPath="/",this.readAt="",this.mode="pinned",this.open=!0,this._loading=!1,this._errors=new Set,this._serverMissing=new Set,this._edits=new Map,this._query=""}focusFirst(){var e=this;this.updateComplete.then(function(){var t=e.renderRoot.querySelector(".route-list a, .param-input, .apply-btn");t&&t.focus()})}willUpdate(e){e.has("open")&&(this.inert=!this.open),e.has("missingParams")&&(this._errors=new Set(this.missingParams),this._serverMissing=new Set(this.missingParams))}updateConfig(e){e.routes!==void 0&&(this.routes=e.routes),e.queryParams!==void 0&&(this.queryParams=e.queryParams),e.missingParams!==void 0&&(this.missingParams=e.missingParams),e.invalidParams!==void 0&&(this.invalidParams=e.invalidParams),e.currentPath!==void 0&&(this.currentPath=e.currentPath),this.readAt=e.readAt||"",this._edits=new Map,this._query=window.location.search,this.renderRoot.querySelectorAll(".param-input").forEach(function(t){t.validity.badInput&&(t.value="")})}setLoading(e){this._loading=e}render(){var e=Object.keys(this.routes).sort(),t=e.length>0,r=this.queryParams.length>0;this.hidden=!t&&!r;var n=new URLSearchParams(this._query);return P`
      ${this.readAt?P`<p class="read-at">Data read on <time datetime=${this.readAt}>${new Date(this.readAt).toLocaleString("en-GB",{dateStyle:"medium",timeStyle:"short"})}</time></p>`:""}
      ${t?this._renderNavigation(e):""}
      ${r?this._renderParams(n):""}
    `}_renderNavigation(e){return P`
      <div class="sitemap">
        <h3>Navigation</h3>
        <ul class="route-list">
          ${e.map(t=>{var r=this.routes[t]||t,n=t===this.currentPath;return P`
              <li class=${n?"active":""}>
                <a href=${t} @click=${o=>this._onRouteClick(o,t)}>${r}</a>
              </li>
            `})}
        </ul>
      </div>
    `}_renderParams(e){return P`
      <h3>Parameters</h3>
      ${this.queryParams.map(t=>this._renderParamGroup(t,e))}
      <button type="button" class="apply-btn"
        ?disabled=${this._loading}
        @click=${this._onApply}>
        ${this._loading?"Loading...":"Apply"}
      </button>
    `}_renderParamGroup(e,t){var r=t.get(e.name),n=null;e.type==="number_range"&&(n=t.get(e.name+"_max")),r===""&&!e.allowEmpty&&(r=null),r===null&&e.default!==void 0&&e.default!==null&&(r=e.default),r=r||"",n=n||"";var o=this._errors.has(e.name),c=o&&this._serverMissing.has(e.name),v=c&&this.invalidParams.find(w=>w.name===e.name),u="param-"+e.name,A=[e.description?u+"-desc":"",e.optionsFailed?u+"-options":"",o?u+"-error":""].filter(Boolean).join(" ");return P`
      <div class="param-group ${c?"missing":""}">
        <label class="param-label" for=${u}>
          ${e.label||e.name}${e.required?P`<span class="required" aria-hidden="true">*</span>`:""}
        </label>
        ${e.description?P`<p class="param-desc" id="${u}-desc">${e.description}</p>`:""}
        ${e.optionsFailed?P`<p class="param-desc param-options-failed" id="${u}-options">Options could not be loaded.</p>`:""}
        ${this._buildInput(e,r,n,o,A)}
        <p class="param-desc param-error" id="${u}-error" ?hidden=${!o}>${v?v.reason:St}</p>
      </div>
    `}_buildInput(e,t,r,n,o){var c=e.type||"string",v=e.options||{},u=n?" invalid":"",A="param-"+e.name,w=n?"true":"false",b=o||M,f=e.required?"true":M,g=this._edits.get(e.name)??t;switch(c){case"number":return P`<input type="number"
          class="param-input${u}" id=${A}
          name=${e.name} .value=${k(g)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${w} aria-describedby=${b}
          placeholder=${e.default!=null?String(e.default):""}
          min=${v.min??""} max=${v.max??""} step=${v.step??""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"number_range":{var _=e.label||e.name,x=this._edits.get(e.name+"_max")??r;if(v.min===void 0||v.max===void 0)return P`
            <div class="range-fields">
              <input type="number" class="param-input${u}"
                id=${A} aria-label="${_} minimum"
                name=${e.name} .value=${k(g)}
                data-required=${e.required} data-param=${e.name}
                aria-required=${f} aria-invalid=${w} aria-describedby=${b}
                placeholder=${e.default??""}
                min=${v.min??""} max=${v.max??""} step=${v.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
              <span class="range-sep">to</span>
              <input type="number" class="param-input"
                id="${A}-max" aria-label="${_} maximum"
                name="${e.name}_max" .value=${k(x)}
                data-required="false" data-param=${e.name}
                aria-describedby=${b}
                placeholder=${v.max??""}
                min=${v.min??""} max=${v.max??""} step=${v.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
            </div>`;var E=v.min,y=v.max,l=v.step!==void 0?v.step:1,p=(m,$)=>isNaN(parseFloat(m))?$:Math.min(Math.max(parseFloat(m),E),y),a=p(g,E),s=p(x,y);return P`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value">${a}</span>
              <span class="range-sep">\u2013</span>
              <span class="range-value">${s}</span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${u}"
                id=${A} aria-label="${_} minimum"
                name=${e.name}
                min=${E} max=${y} step=${l} .value=${k(String(a))}
                data-required=${e.required} data-param=${e.name}
                aria-invalid=${w} aria-describedby=${b}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${A}-max" aria-label="${_} maximum"
                name="${e.name}_max"
                min=${E} max=${y} step=${l} .value=${k(String(s))}
                data-required="false" data-param=${e.name}
                aria-describedby=${b}
                @input=${this._onRangeInput}>
            </div>
          </div>`}case"select":{var d=v.items||[],h=t===""||d.some(m=>m.value===t);return P`
          <select class="param-input param-select${u}" id=${A}
            name=${e.name} data-required=${e.required} data-param=${e.name}
            aria-required=${f} aria-invalid=${w} aria-describedby=${b}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            <option value="" .selected=${k(g==="")}>${e.required?"Please choose":"-- Select --"}</option>
            ${h?"":P`<option value=${t} .selected=${k(g===t)}>${t} (not in the list)</option>`}
            ${d.map(m=>P`
              <option value=${m.value} .selected=${k(g===m.value)}>
                ${m.label||m.value}
              </option>
            `)}
          </select>`}case"date":return P`<input type="date" class="param-input${u}" id=${A}
          name=${e.name} .value=${k(g)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${w} aria-describedby=${b}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"date_time":return P`<input type="datetime-local" class="param-input${u}" id=${A}
          name=${e.name} .value=${k(g)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${w} aria-describedby=${b}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;default:return P`<input type="text" class="param-input${u}" id=${A}
          name=${e.name} .value=${k(g)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${w} aria-describedby=${b}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`}}_onRouteClick(e,t){e.preventDefault(),this.dispatchEvent(new CustomEvent("bino-navigate",{detail:{path:t},bubbles:!0,composed:!0}))}_onKeypress(e){e.key==="Enter"&&this._onApply()}_onInputChange(e){var t=e.target.dataset.param;if(this._edits.set(e.target.name,e.target.value),this._serverMissing.has(t)){var r=new Set(this._serverMissing);r.delete(t),this._serverMissing=r}if(this._errors.has(t)){var n=new Set(this._errors);n.delete(t),this._errors=n}}_onRangeInput(e){var t=e.target.parentElement.querySelector(".range-min"),r=e.target.parentElement.querySelector(".range-max");parseFloat(t.value)>parseFloat(r.value)&&(e.target===t?t.value=r.value:r.value=t.value),this._onInputChange(e),this.requestUpdate()}_onApply(){var e=this.renderRoot.querySelectorAll(".param-input"),t=new URLSearchParams,r=!0,n=new Set;e.forEach(function(o){var c=o.name,v=o.value.trim(),u=o.dataset.required==="true";u&&!v?(n.add(o.dataset.param),r=!1):v&&t.set(c,v)}),this._errors=n,r&&this.dispatchEvent(new CustomEvent("bino-apply-params",{detail:{params:t},bubbles:!0,composed:!0}))}};customElements.define("bino-control-panel",Ce);var R=window.__binoServeConfig||{},fe=R.routes||{},ee=R.queryParams||[],F=R.missingParams||[],V=R.invalidParams||[],te=R.currentPath||"/",xt=R.currentURL||"/",Me=R.initialContextBase64||"";function me(){return window.location.pathname+window.location.search}var Te=class extends L{static properties={narrow:{type:Boolean,reflect:!0},sidebarOpen:{type:Boolean,reflect:!0,attribute:"sidebar-open"},chromeless:{type:Boolean,reflect:!0}};static styles=Y`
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
  `;constructor(){super(),this.narrow=!1,this.sidebarOpen=!0,this.chromeless=!1}render(){return P`
      <bino-control-panel id="panel"></bino-control-panel>
      <div id="outlet"><slot></slot></div>
      <div id="scrim" @click=${this._closeSidebar}></div>
      <button id="sidebar-toggle" type="button"
        aria-controls="panel"
        aria-expanded=${this.sidebarOpen?"true":"false"}
        aria-label=${this.sidebarOpen?"Close sidebar":"Open sidebar"}
        @click=${this._toggleSidebar}>
        ${this.sidebarOpen?P`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M5 5l10 10M15 5L5 15" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`:P`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M3.5 5.5h13M3.5 10h13M3.5 14.5h13" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`}
      </button>
    `}firstUpdated(){this._controlPanel=this.renderRoot.querySelector("bino-control-panel"),this._outlet=this.renderRoot.getElementById("outlet"),this._fit=rt(this._outlet),this._shownURL=me(),this._controlPanel&&this._controlPanel.updateConfig({routes:fe,queryParams:ee,missingParams:F,invalidParams:V,currentPath:te,readAt:R.readAt}),this._syncChrome(),this._mq=window.matchMedia("(min-width: 1024px)"),this._mq.addEventListener("change",this._syncMode.bind(this)),this._syncMode(),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-apply-params",this._onApplyParams.bind(this)),this.addEventListener("bino-navigate",this._onNavigate.bind(this)),this._initContent()}_syncMode(){var e=this._mq.matches;this.narrow=!e,this.sidebarOpen=e,this._controlPanel&&(this._controlPanel.mode=e?"pinned":"drawer",this._controlPanel.open=this.sidebarOpen)}_syncChrome(){this.chromeless=Object.keys(fe).length===0&&ee.length===0}_toggleSidebar(){this.sidebarOpen=!this.sidebarOpen,this._controlPanel&&(this._controlPanel.open=this.sidebarOpen,this.narrow&&this.sidebarOpen&&this._controlPanel.focusFirst())}_closeSidebar(){if(this.sidebarOpen){this.sidebarOpen=!1,this._controlPanel&&(this._controlPanel.open=!1);var e=this.renderRoot.getElementById("sidebar-toggle");e&&e.focus()}}_onKeydown(e){e.key==="Escape"&&this.narrow&&this.sidebarOpen&&this._closeSidebar()}_initContent(){if(R.error){this._showPageError(R.error);return}if(F&&F.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}var e=this;Promise.resolve().then(()=>(Pe(),tt)).then(function(t){t.waitForEngine().then(function(){e._injectInitialContent()})})}_injectInitialContent(){if(Me){var e=ue(Me),t=new DOMParser;Ee(e,t),Me=null,this._fit.rebind()}}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),ce(P`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){var e=document.querySelector("bn-context");e&&e.remove(),this._removeBanners()}_showMissingParamsMessage(){this._clearPage();var e=V.length===0?"Required parameters missing":V.length===1?"This value cannot be used":"These values cannot be used";this._addBanner(P`
      <strong>${e}</strong>
      ${V.map(function(t){var r=ee.find(function(n){return n.name===t.name});return P`<p>${r.label||r.name}: "${t.value}" is not allowed. ${t.reason}</p>`})}
      ${F.length>V.length?P`<p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(P`
      ${e.status===404?P`<strong>Page not found</strong><p>There is no page at this address. Choose a page in the menu.</p>`:P`<strong>This page could not be loaded</strong><p>Something went wrong on the server. Try again later.</p>`}
      <p>Error ID: ${e.id}. Please add it when you report this problem.</p>`)}_onApplyParams(e){this.narrow&&this._closeSidebar();var t=e.detail.params,r=te,n=t.toString();n&&(r+="?"+n),this._navigateTo(r)}_onNavigate(e){this.narrow&&this._closeSidebar();var t=e.detail.path;this._navigateTo(t)}_navigateTo(e){if(R.error){window.location.assign(e);return}this._loadContent(e,!0)}_loadContent(e,t){var r=this,n=this._loadSeq=(this._loadSeq||0)+1;t||(this._urlAhead=!0);var o=document.querySelector("bn-context");o&&(o.style.opacity="0.5"),this._controlPanel&&this._controlPanel.setLoading(!0);var c=new DOMParser;function v(u){return fetch(e,{headers:{"X-Requested-With":"bino-serve"}}).then(function(A){var w=A.headers.get("Retry-After");return u&&A.status===503&&w&&w<=30?new Promise(function(b){setTimeout(b,w*1e3)}).then(function(){return n===r._loadSeq?v(!1):null}):A.text().then(function(b){return{response:A,text:b}})})}v(!0).catch(function(){throw new Error("The server did not answer.")}).then(function(u){if(n===r._loadSeq){var A=c.parseFromString(u.text,"text/html"),w=A.getElementById("bino-serve-config");if(!w)throw new Error(u.response.ok?"The answer is no page of this report.":"The server answered with HTTP "+u.response.status+".");var b=w.textContent,f=b.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/),g={};if(f&&f[1])try{g=JSON.parse(f[1])}catch(h){console.error("bino: failed to parse config",h)}var _=g.missingParams||[],x=g.queryParams||[],E=g.currentPath||te,y=g.initialContextBase64||"";F=_,V=g.invalidParams||[],ee=x,te=E;var l=document.querySelector("bn-context");if(y){var p=ue(y),a=c.parseFromString(p,"text/html"),s=a.querySelector("bn-context");s&&(l?l.replaceWith(s):r.appendChild(s),r._removeBanners(),r._fit.rebind(),r._outlet.scrollTop=0)}else g.error?r._showPageError(g.error):F.length>0&&r._showMissingParamsMessage();t&&history.pushState(null,"",e);var d=A.querySelector("title");d&&(document.title=d.textContent),r._controlPanel&&(r._controlPanel.updateConfig({routes:fe,queryParams:ee,missingParams:F,invalidParams:V,currentPath:te,readAt:g.readAt}),r._controlPanel.setLoading(!1)),r._syncChrome(),r._shownURL=me(),r._urlAhead=!1}}).catch(function(u){if(n===r._loadSeq){if(console.error("bino: navigation failed",u),r._controlPanel&&r._controlPanel.setLoading(!1),t&&!r._urlAhead){o&&(o.style.opacity="1"),r._showLoadError(u.message,!0);return}r._showLoadError(u.message),r._urlAhead=!1}})}_showLoadError(e,t){this._loadError&&this._loadError.remove(),t||(this._clearPage(),this._controlPanel&&(this._controlPanel.readAt=""),this._shownURL=null);var r=this.querySelector("bn-context, .bino-missing-params-banner");this._loadError=this._addBanner(P`
      <strong>The page could not be loaded</strong>
      <p>${e} Try again, or reload this page.</p>
      ${r?P`<p>The page below has not changed.</p>`:""}`)}};customElements.define("bino-serve-shell",Te);document.addEventListener("click",function(i){var e=i.target.closest("a[href]");if(e){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var r=new URL(t,window.location.origin),n=r.pathname;if(fe.hasOwnProperty(n)){i.preventDefault();var o=document.querySelector("bino-serve-shell");o&&o._navigateTo(n+r.search)}}}});window.addEventListener("popstate",function(){var i=document.querySelector("bino-serve-shell");i&&(i._urlAhead||i._shownURL!==me())&&i._loadContent(me(),!1)});R.error||history.replaceState(null,"",xt+window.location.hash);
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
