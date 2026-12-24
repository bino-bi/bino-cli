var at=Object.defineProperty;var qe=(i,e,t)=>()=>{if(t)throw t[0];try{return i&&(e=i(i=0)),e}catch(r){throw t=[r],r}};var ot=(i,e)=>{for(var t in e)at(i,t,{get:e[t],enumerable:!0})};var Xe,Qe=qe(()=>{Xe=(function(){"use strict";let i=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:i,afterNodeAdded:i,beforeNodeMorphed:i,afterNodeMorphed:i,beforeNodeRemoved:i,afterNodeRemoved:i,beforeAttributeUpdated:i},head:{style:"merge",shouldPreserve:f=>f.getAttribute("im-preserve")==="true",shouldReAppend:f=>f.getAttribute("im-re-append")==="true",shouldRemove:i,afterHeadMorphed:i},restoreFocus:!0};function t(f,y,_={}){f=x(f);let E=$(y),S=A(f,E,_),b=n(S,()=>p(S,f,E,l=>l.morphStyle==="innerHTML"?(o(l,f,E),Array.from(f.childNodes)):r(l,f,E)));return S.pantry.remove(),b}function r(f,y,_){let E=$(y);return o(f,E,_,y,y.nextSibling),Array.from(E.childNodes)}function n(f,y){if(!f.config.restoreFocus)return y();let _=document.activeElement;if(!(_ instanceof HTMLInputElement||_ instanceof HTMLTextAreaElement))return y();let{id:E,selectionStart:S,selectionEnd:b}=_,l=y();return E&&E!==document.activeElement?.getAttribute("id")&&(_=f.target.querySelector(`[id="${E}"]`),_?.focus()),_&&!_.selectionEnd&&b&&_.setSelectionRange(S,b),l}let o=(function(){function f(s,a,d,u=null,v=null){a instanceof HTMLTemplateElement&&d instanceof HTMLTemplateElement&&(a=a.content,d=d.content),u||=a.firstChild;for(let g of d.childNodes){if(u&&u!=v){let P=_(s,g,u,v);if(P){P!==u&&S(s,u,P),c(P,g,s),u=P.nextSibling;continue}}if(g instanceof Element){let P=g.getAttribute("id");if(s.persistentIds.has(P)){let L=b(a,P,u,s);c(L,g,s),u=L.nextSibling;continue}}let w=y(a,g,u,s);w&&(u=w.nextSibling)}for(;u&&u!=v;){let g=u;u=u.nextSibling,E(s,g)}}function y(s,a,d,u){if(u.callbacks.beforeNodeAdded(a)===!1)return null;if(u.idMap.has(a)){let v=document.createElement(a.tagName);return s.insertBefore(v,d),c(v,a,u),u.callbacks.afterNodeAdded(v),v}else{let v=document.importNode(a,!0);return s.insertBefore(v,d),u.callbacks.afterNodeAdded(v),v}}let _=(function(){function s(u,v,g,w){let P=null,L=v.nextSibling,ke=0,q=g;for(;q&&q!=w;){if(d(q,v)){if(a(u,q,v))return q;P===null&&(u.idMap.has(q)||(P=q))}if(P===null&&L&&d(q,L)&&(ke++,L=L.nextSibling,ke>=2&&(P=void 0)),u.activeElementAndParents.includes(q))break;q=q.nextSibling}return P||null}function a(u,v,g){let w=u.idMap.get(v),P=u.idMap.get(g);if(!P||!w)return!1;for(let L of w)if(P.has(L))return!0;return!1}function d(u,v){let g=u,w=v;return g.nodeType===w.nodeType&&g.tagName===w.tagName&&(!g.getAttribute?.("id")||g.getAttribute?.("id")===w.getAttribute?.("id"))}return s})();function E(s,a){if(s.idMap.has(a))h(s.pantry,a,null);else{if(s.callbacks.beforeNodeRemoved(a)===!1)return;a.parentNode?.removeChild(a),s.callbacks.afterNodeRemoved(a)}}function S(s,a,d){let u=a;for(;u&&u!==d;){let v=u;u=u.nextSibling,E(s,v)}return u}function b(s,a,d,u){let v=u.target.getAttribute?.("id")===a&&u.target||u.target.querySelector(`[id="${a}"]`)||u.pantry.querySelector(`[id="${a}"]`);return l(v,u),h(s,v,d),v}function l(s,a){let d=s.getAttribute("id");for(;s=s.parentNode;){let u=a.idMap.get(s);u&&(u.delete(d),u.size||a.idMap.delete(s))}}function h(s,a,d){if(s.moveBefore)try{s.moveBefore(a,d)}catch{s.insertBefore(a,d)}else s.insertBefore(a,d)}return f})(),c=(function(){function f(l,h,s){return s.ignoreActive&&l===document.activeElement?null:(s.callbacks.beforeNodeMorphed(l,h)===!1||(l instanceof HTMLHeadElement&&s.head.ignore||(l instanceof HTMLHeadElement&&s.head.style!=="morph"?m(l,h,s):(y(l,h,s),b(l,s)||o(s,l,h))),s.callbacks.afterNodeMorphed(l,h)),l)}function y(l,h,s){let a=h.nodeType;if(a===1){let d=l,u=h,v=d.attributes,g=u.attributes;for(let w of g)S(w.name,d,"update",s)||d.getAttribute(w.name)!==w.value&&d.setAttribute(w.name,w.value);for(let w=v.length-1;0<=w;w--){let P=v[w];if(P&&!u.hasAttribute(P.name)){if(S(P.name,d,"remove",s))continue;d.removeAttribute(P.name)}}b(d,s)||_(d,u,s)}(a===8||a===3)&&l.nodeValue!==h.nodeValue&&(l.nodeValue=h.nodeValue)}function _(l,h,s){if(l instanceof HTMLInputElement&&h instanceof HTMLInputElement&&h.type!=="file"){let a=h.value,d=l.value;E(l,h,"checked",s),E(l,h,"disabled",s),h.hasAttribute("value")?d!==a&&(S("value",l,"update",s)||(l.setAttribute("value",a),l.value=a)):S("value",l,"remove",s)||(l.value="",l.removeAttribute("value"))}else if(l instanceof HTMLOptionElement&&h instanceof HTMLOptionElement)E(l,h,"selected",s);else if(l instanceof HTMLTextAreaElement&&h instanceof HTMLTextAreaElement){let a=h.value,d=l.value;if(S("value",l,"update",s))return;a!==d&&(l.value=a),l.firstChild&&l.firstChild.nodeValue!==a&&(l.firstChild.nodeValue=a)}}function E(l,h,s,a){let d=h[s],u=l[s];if(d!==u){let v=S(s,l,"update",a);v||(l[s]=h[s]),d?v||l.setAttribute(s,""):S(s,l,"remove",a)||l.removeAttribute(s)}}function S(l,h,s,a){return l==="value"&&a.ignoreActiveValue&&h===document.activeElement?!0:a.callbacks.beforeAttributeUpdated(l,h,s)===!1}function b(l,h){return!!h.ignoreActiveValue&&l===document.activeElement&&l!==document.body}return f})();function p(f,y,_,E){if(f.head.block){let S=y.querySelector("head"),b=_.querySelector("head");if(S&&b){let l=m(S,b,f);return Promise.all(l).then(()=>{let h=Object.assign(f,{head:{block:!1,ignore:!0}});return E(h)})}}return E(f)}function m(f,y,_){let E=[],S=[],b=[],l=[],h=new Map;for(let a of y.children)h.set(a.outerHTML,a);for(let a of f.children){let d=h.has(a.outerHTML),u=_.head.shouldReAppend(a),v=_.head.shouldPreserve(a);d||v?u?S.push(a):(h.delete(a.outerHTML),b.push(a)):_.head.style==="append"?u&&(S.push(a),l.push(a)):_.head.shouldRemove(a)!==!1&&S.push(a)}l.push(...h.values());let s=[];for(let a of l){let d=document.createRange().createContextualFragment(a.outerHTML).firstChild;if(_.callbacks.beforeNodeAdded(d)!==!1){if("href"in d&&d.href||"src"in d&&d.src){let u,v=new Promise(function(g){u=g});d.addEventListener("load",function(){u()}),s.push(v)}f.appendChild(d),_.callbacks.afterNodeAdded(d),E.push(d)}}for(let a of S)_.callbacks.beforeNodeRemoved(a)!==!1&&(f.removeChild(a),_.callbacks.afterNodeRemoved(a));return _.head.afterHeadMorphed(f,{added:E,kept:b,removed:S}),s}let A=(function(){function f(s,a,d){let{persistentIds:u,idMap:v}=l(s,a),g=y(d),w=g.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(w))throw`Do not understand how to morph style ${w}`;return{target:s,newContent:a,config:g,morphStyle:w,ignoreActive:g.ignoreActive,ignoreActiveValue:g.ignoreActiveValue,restoreFocus:g.restoreFocus,idMap:v,persistentIds:u,pantry:_(),activeElementAndParents:E(s),callbacks:g.callbacks,head:g.head}}function y(s){let a=Object.assign({},e);return Object.assign(a,s),a.callbacks=Object.assign({},e.callbacks,s.callbacks),a.head=Object.assign({},e.head,s.head),a}function _(){let s=document.createElement("div");return s.hidden=!0,document.body.insertAdjacentElement("afterend",s),s}function E(s){let a=[],d=document.activeElement;if(d?.tagName!=="BODY"&&s.contains(d))for(;d&&(a.push(d),d!==s);)d=d.parentElement;return a}function S(s){let a=Array.from(s.querySelectorAll("[id]"));return s.getAttribute?.("id")&&a.push(s),a}function b(s,a,d,u){for(let v of u){let g=v.getAttribute("id");if(a.has(g)){let w=v;for(;w;){let P=s.get(w);if(P==null&&(P=new Set,s.set(w,P)),P.add(g),w===d)break;w=w.parentElement}}}}function l(s,a){let d=S(s),u=S(a),v=h(d,u),g=new Map;b(g,v,s,d);let w=a.__idiomorphRoot||a;return b(g,v,w,u),{persistentIds:v,idMap:g}}function h(s,a){let d=new Set,u=new Map;for(let{id:g,tagName:w}of s)u.has(g)?d.add(g):u.set(g,w);let v=new Set;for(let{id:g,tagName:w}of a)v.has(g)?d.add(g):u.get(g)===w&&v.add(g);for(let g of d)v.delete(g);return v}return f})(),{normalizeElement:x,normalizeParent:$}=(function(){let f=new WeakSet;function y(b){return b instanceof Document?b.documentElement:b}function _(b){if(b==null)return document.createElement("div");if(typeof b=="string")return _(S(b));if(f.has(b))return b;if(b instanceof Node){if(b.parentNode)return new E(b);{let l=document.createElement("div");return l.append(b),l}}else{let l=document.createElement("div");for(let h of[...b])l.append(h);return l}}class E{constructor(l){this.originalNode=l,this.realParentNode=l.parentNode,this.previousSibling=l.previousSibling,this.nextSibling=l.nextSibling}get childNodes(){let l=[],h=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;h&&h!=this.nextSibling;)l.push(h),h=h.nextSibling;return l}querySelectorAll(l){return this.childNodes.reduce((h,s)=>{if(s instanceof Element){s.matches(l)&&h.push(s);let a=s.querySelectorAll(l);for(let d=0;d<a.length;d++)h.push(a[d])}return h},[])}insertBefore(l,h){return this.realParentNode.insertBefore(l,h)}moveBefore(l,h){return this.realParentNode.moveBefore(l,h)}get __idiomorphRoot(){return this.originalNode}}function S(b){let l=new DOMParser,h=b.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(h.match(/<\/html>/)||h.match(/<\/head>/)||h.match(/<\/body>/)){let s=l.parseFromString(b,"text/html");if(h.match(/<\/html>/))return f.add(s),s;{let a=s.firstChild;return a&&f.add(a),a}}else{let a=l.parseFromString("<body><template>"+b+"</template></body>","text/html").body.querySelector("template").content;return f.add(a),a}}return{normalizeElement:y,normalizeParent:_}})();return{morph:t,defaults:e}})()});var tt={};ot(tt,{appBase:()=>et,decodeBase64:()=>he,escapeHtml:()=>$t,normalizePath:()=>Ze,swapContext:()=>Ee,viewPath:()=>_t,waitForEngine:()=>yt});function he(i){if(!i)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(i),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function $t(i){var e=document.createElement("div");return e.textContent=i,e.innerHTML}function Ze(i){return i?i.charAt(0)==="/"?i:"/"+i:"/"}function et(){var i=document.querySelector("base");if(!i||!i.href)return"";var e=new URL(i.href,window.location.href).pathname;return e==="/"?"":e.replace(/\/+$/,"")}function _t(){var i=et(),e=window.location.pathname||"/";return i&&(e===i||e.indexOf(i+"/")===0)&&(e=e.slice(i.length)),Ze(e)}function yt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Ee(i,e){if(!i)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(i,"text/html"),r=t.querySelector("bn-context"),n=document.querySelector("bn-context");return r?n?(At(n,r),Xe.morph(n,r.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(o,c,p){if(o==="class"&&c.tagName&&c.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function At(i,e){for(var t=0;t<e.attributes.length;t++){var r=e.attributes[t];r.name!=="class"&&i.getAttribute(r.name)!==r.value&&i.setAttribute(r.name,r.value)}for(var n=i.attributes.length-1;n>=0;n--){var o=i.attributes[n].name;o!=="class"&&(e.hasAttribute(o)||i.removeAttribute(o))}}var Pe=qe(()=>{Qe()});var re=globalThis,ie=re.ShadowRoot&&(re.ShadyCSS===void 0||re.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,ve=Symbol(),Re=new WeakMap,K=class{constructor(e,t,r){if(this._$cssResult$=!0,r!==ve)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(ie&&e===void 0){let r=t!==void 0&&t.length===1;r&&(e=Re.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),r&&Re.set(t,e))}return e}toString(){return this.cssText}},Le=i=>new K(typeof i=="string"?i:i+"",void 0,ve),Y=(i,...e)=>{let t=i.length===1?i[0]:e.reduce((r,n,o)=>r+(c=>{if(c._$cssResult$===!0)return c.cssText;if(typeof c=="number")return c;throw Error("Value passed to 'css' function must be a 'css' function result: "+c+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+i[o+1],i[0]);return new K(t,i,ve)},Oe=(i,e)=>{if(ie)i.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let r=document.createElement("style"),n=re.litNonce;n!==void 0&&r.setAttribute("nonce",n),r.textContent=t.cssText,i.appendChild(r)}},ge=ie?i=>i:i=>i instanceof CSSStyleSheet?(e=>{let t="";for(let r of e.cssRules)t+=r.cssText;return Le(t)})(i):i;var{is:lt,defineProperty:dt,getOwnPropertyDescriptor:ct,getOwnPropertyNames:ut,getOwnPropertySymbols:ht,getPrototypeOf:pt}=Object,ne=globalThis,He=ne.trustedTypes,ft=He?He.emptyScript:"",mt=ne.reactiveElementPolyfillSupport,G=(i,e)=>i,be={toAttribute(i,e){switch(e){case Boolean:i=i?ft:null;break;case Object:case Array:i=i==null?i:JSON.stringify(i)}return i},fromAttribute(i,e){let t=i;switch(e){case Boolean:t=i!==null;break;case Number:t=i===null?null:Number(i);break;case Object:case Array:try{t=JSON.parse(i)}catch{t=null}}return t}},Ne=(i,e)=>!lt(i,e),Ue={attribute:!0,type:String,converter:be,reflect:!1,useDefault:!1,hasChanged:Ne};Symbol.metadata??=Symbol("metadata"),ne.litPropertyMetadata??=new WeakMap;var O=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Ue){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let r=Symbol(),n=this.getPropertyDescriptor(e,r,t);n!==void 0&&dt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,r){let{get:n,set:o}=ct(this.prototype,e)??{get(){return this[t]},set(c){this[t]=c}};return{get:n,set(c){let p=n?.call(this);o?.call(this,c),this.requestUpdate(e,p,r)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Ue}static _$Ei(){if(this.hasOwnProperty(G("elementProperties")))return;let e=pt(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(G("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(G("properties"))){let t=this.properties,r=[...ut(t),...ht(t)];for(let n of r)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[r,n]of t)this.elementProperties.set(r,n)}this._$Eh=new Map;for(let[t,r]of this.elementProperties){let n=this._$Eu(t,r);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let r=new Set(e.flat(1/0).reverse());for(let n of r)t.unshift(ge(n))}else e!==void 0&&t.push(ge(e));return t}static _$Eu(e,t){let r=t.attribute;return r===!1?void 0:typeof r=="string"?r:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let r of t.keys())this.hasOwnProperty(r)&&(e.set(r,this[r]),delete this[r]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return Oe(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,r){this._$AK(e,r)}_$ET(e,t){let r=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,r);if(n!==void 0&&r.reflect===!0){let o=(r.converter?.toAttribute!==void 0?r.converter:be).toAttribute(t,r.type);this._$Em=e,o==null?this.removeAttribute(n):this.setAttribute(n,o),this._$Em=null}}_$AK(e,t){let r=this.constructor,n=r._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let o=r.getPropertyOptions(n),c=typeof o.converter=="function"?{fromAttribute:o.converter}:o.converter?.fromAttribute!==void 0?o.converter:be;this._$Em=n;let p=c.fromAttribute(t,o.type);this[n]=p??this._$Ej?.get(n)??p,this._$Em=null}}requestUpdate(e,t,r,n=!1,o){if(e!==void 0){let c=this.constructor;if(n===!1&&(o=this[e]),r??=c.getPropertyOptions(e),!((r.hasChanged??Ne)(o,t)||r.useDefault&&r.reflect&&o===this._$Ej?.get(e)&&!this.hasAttribute(c._$Eu(e,r))))return;this.C(e,t,r)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:r,reflect:n,wrapped:o},c){r&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,c??t??this[e]),o!==!0||c!==void 0)||(this._$AL.has(e)||(this.hasUpdated||r||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,o]of this._$Ep)this[n]=o;this._$Ep=void 0}let r=this.constructor.elementProperties;if(r.size>0)for(let[n,o]of r){let{wrapped:c}=o,p=this[n];c!==!0||this._$AL.has(n)||p===void 0||this.C(n,void 0,o,p)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(r=>r.hostUpdate?.()),this.update(t)):this._$EM()}catch(r){throw e=!1,this._$EM(),r}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};O.elementStyles=[],O.shadowRootOptions={mode:"open"},O[G("elementProperties")]=new Map,O[G("finalized")]=new Map,mt?.({ReactiveElement:O}),(ne.reactiveElementVersions??=[]).push("2.1.2");var _e=globalThis,Be=i=>i,se=_e.trustedTypes,Ie=se?se.createPolicy("lit-html",{createHTML:i=>i}):void 0,ye="$lit$",H=`lit$${Math.random().toFixed(9).slice(2)}$`,Ae="?"+H,vt=`<${Ae}>`,I=document,X=()=>I.createComment(""),Q=i=>i===null||typeof i!="object"&&typeof i!="function",we=Array.isArray,We=i=>we(i)||typeof i?.[Symbol.iterator]=="function",$e=`[ 	
\f\r]`,J=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,ze=/-->/g,De=/>/g,N=RegExp(`>|${$e}(?:([^\\s"'>=/]+)(${$e}*=${$e}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Fe=/'/g,je=/"/g,Ke=/^(?:script|style|textarea|title)$/i,Se=i=>(e,...t)=>({_$litType$:i,strings:e,values:t}),C=Se(1),kt=Se(2),qt=Se(3),T=Symbol.for("lit-noChange"),M=Symbol.for("lit-nothing"),Ve=new WeakMap,B=I.createTreeWalker(I,129);function Ye(i,e){if(!we(i)||!i.hasOwnProperty("raw"))throw Error("invalid template strings array");return Ie!==void 0?Ie.createHTML(e):e}var Ge=(i,e)=>{let t=i.length-1,r=[],n,o=e===2?"<svg>":e===3?"<math>":"",c=J;for(let p=0;p<t;p++){let m=i[p],A,x,$=-1,f=0;for(;f<m.length&&(c.lastIndex=f,x=c.exec(m),x!==null);)f=c.lastIndex,c===J?x[1]==="!--"?c=ze:x[1]!==void 0?c=De:x[2]!==void 0?(Ke.test(x[2])&&(n=RegExp("</"+x[2],"g")),c=N):x[3]!==void 0&&(c=N):c===N?x[0]===">"?(c=n??J,$=-1):x[1]===void 0?$=-2:($=c.lastIndex-x[2].length,A=x[1],c=x[3]===void 0?N:x[3]==='"'?je:Fe):c===je||c===Fe?c=N:c===ze||c===De?c=J:(c=N,n=void 0);let y=c===N&&i[p+1].startsWith("/>")?" ":"";o+=c===J?m+vt:$>=0?(r.push(A),m.slice(0,$)+ye+m.slice($)+H+y):m+H+($===-2?p:y)}return[Ye(i,o+(i[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),r]},Z=class i{constructor({strings:e,_$litType$:t},r){let n;this.parts=[];let o=0,c=0,p=e.length-1,m=this.parts,[A,x]=Ge(e,t);if(this.el=i.createElement(A,r),B.currentNode=this.el.content,t===2||t===3){let $=this.el.content.firstChild;$.replaceWith(...$.childNodes)}for(;(n=B.nextNode())!==null&&m.length<p;){if(n.nodeType===1){if(n.hasAttributes())for(let $ of n.getAttributeNames())if($.endsWith(ye)){let f=x[c++],y=n.getAttribute($).split(H),_=/([.?@])?(.*)/.exec(f);m.push({type:1,index:o,name:_[2],strings:y,ctor:_[1]==="."?oe:_[1]==="?"?le:_[1]==="@"?de:D}),n.removeAttribute($)}else $.startsWith(H)&&(m.push({type:6,index:o}),n.removeAttribute($));if(Ke.test(n.tagName)){let $=n.textContent.split(H),f=$.length-1;if(f>0){n.textContent=se?se.emptyScript:"";for(let y=0;y<f;y++)n.append($[y],X()),B.nextNode(),m.push({type:2,index:++o});n.append($[f],X())}}}else if(n.nodeType===8)if(n.data===Ae)m.push({type:2,index:o});else{let $=-1;for(;($=n.data.indexOf(H,$+1))!==-1;)m.push({type:7,index:o}),$+=H.length-1}o++}}static createElement(e,t){let r=I.createElement("template");return r.innerHTML=e,r}};function z(i,e,t=i,r){if(e===T)return e;let n=r!==void 0?t._$Co?.[r]:t._$Cl,o=Q(e)?void 0:e._$litDirective$;return n?.constructor!==o&&(n?._$AO?.(!1),o===void 0?n=void 0:(n=new o(i),n._$AT(i,t,r)),r!==void 0?(t._$Co??=[])[r]=n:t._$Cl=n),n!==void 0&&(e=z(i,n._$AS(i,e.values),n,r)),e}var ae=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:r}=this._$AD,n=(e?.creationScope??I).importNode(t,!0);B.currentNode=n;let o=B.nextNode(),c=0,p=0,m=r[0];for(;m!==void 0;){if(c===m.index){let A;m.type===2?A=new W(o,o.nextSibling,this,e):m.type===1?A=new m.ctor(o,m.name,m.strings,this,e):m.type===6&&(A=new ce(o,this,e)),this._$AV.push(A),m=r[++p]}c!==m?.index&&(o=B.nextNode(),c++)}return B.currentNode=I,n}p(e){let t=0;for(let r of this._$AV)r!==void 0&&(r.strings!==void 0?(r._$AI(e,r,t),t+=r.strings.length-2):r._$AI(e[t])),t++}},W=class i{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,r,n){this.type=2,this._$AH=M,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=r,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=z(this,e,t),Q(e)?e===M||e==null||e===""?(this._$AH!==M&&this._$AR(),this._$AH=M):e!==this._$AH&&e!==T&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):We(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==M&&Q(this._$AH)?this._$AA.nextSibling.data=e:this.T(I.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:r}=e,n=typeof r=="number"?this._$AC(e):(r.el===void 0&&(r.el=Z.createElement(Ye(r.h,r.h[0]),this.options)),r);if(this._$AH?._$AD===n)this._$AH.p(t);else{let o=new ae(n,this),c=o.u(this.options);o.p(t),this.T(c),this._$AH=o}}_$AC(e){let t=Ve.get(e.strings);return t===void 0&&Ve.set(e.strings,t=new Z(e)),t}k(e){we(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,r,n=0;for(let o of e)n===t.length?t.push(r=new i(this.O(X()),this.O(X()),this,this.options)):r=t[n],r._$AI(o),n++;n<t.length&&(this._$AR(r&&r._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let r=Be(e).nextSibling;Be(e).remove(),e=r}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},D=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,r,n,o){this.type=1,this._$AH=M,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=o,r.length>2||r[0]!==""||r[1]!==""?(this._$AH=Array(r.length-1).fill(new String),this.strings=r):this._$AH=M}_$AI(e,t=this,r,n){let o=this.strings,c=!1;if(o===void 0)e=z(this,e,t,0),c=!Q(e)||e!==this._$AH&&e!==T,c&&(this._$AH=e);else{let p=e,m,A;for(e=o[0],m=0;m<o.length-1;m++)A=z(this,p[r+m],t,m),A===T&&(A=this._$AH[m]),c||=!Q(A)||A!==this._$AH[m],A===M?e=M:e!==M&&(e+=(A??"")+o[m+1]),this._$AH[m]=A}c&&!n&&this.j(e)}j(e){e===M?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},oe=class extends D{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===M?void 0:e}},le=class extends D{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==M)}},de=class extends D{constructor(e,t,r,n,o){super(e,t,r,n,o),this.type=5}_$AI(e,t=this){if((e=z(this,e,t,0)??M)===T)return;let r=this._$AH,n=e===M&&r!==M||e.capture!==r.capture||e.once!==r.once||e.passive!==r.passive,o=e!==M&&(r===M||n);n&&this.element.removeEventListener(this.name,this,r),o&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},ce=class{constructor(e,t,r){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=r}get _$AU(){return this._$AM._$AU}_$AI(e){z(this,e)}},Je={M:ye,P:H,A:Ae,C:1,L:Ge,R:ae,D:We,V:z,I:W,H:D,N:le,U:de,B:oe,F:ce},gt=_e.litHtmlPolyfillSupport;gt?.(Z,W),(_e.litHtmlVersions??=[]).push("3.3.2");var ue=(i,e,t)=>{let r=t?.renderBefore??e,n=r._$litPart$;if(n===void 0){let o=t?.renderBefore??null;r._$litPart$=n=new W(e.insertBefore(X(),o),o,void 0,t??{})}return n._$AI(i),n};var xe=globalThis,R=class extends O{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=ue(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return T}};R._$litElement$=!0,R.finalized=!0,xe.litElementHydrateSupport?.({LitElement:R});var bt=xe.litElementPolyfillSupport;bt?.({LitElement:R});(xe.litElementVersions??=[]).push("4.2.2");Pe();function rt(i){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,r()},0))}function r(){var p=document.querySelector("bn-context");if(p){var m=getComputedStyle(p),A=p.clientWidth-parseFloat(m.paddingLeft)-parseFloat(m.paddingRight);A<=0||p.querySelectorAll(":scope > bn-layout-page").forEach(function(x){var $=x.offsetWidth,f=x.offsetHeight;if(!($<=0)){var y=Math.min(1,A/$);x.style.setProperty("--bino-fit-scale",String(y)),x.style.setProperty("--bino-fit-w",$+"px"),x.style.setProperty("--bino-fit-h",f+"px")}})}}var n=new ResizeObserver(t);n.observe(i);var o=new ResizeObserver(t);function c(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(p){o.observe(p)}),t()}return{rebind:c,schedule:t}}var F={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},it=i=>(...e)=>({_$litDirective$:i,values:e}),pe=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,r){this._$Ct=e,this._$AM=t,this._$Ci=r}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var{I:Jt}=Je;var nt=i=>i.strings===void 0;var wt={},st=(i,e=wt)=>i._$AH=e;var k=it(class extends pe{constructor(i){if(super(i),i.type!==F.PROPERTY&&i.type!==F.ATTRIBUTE&&i.type!==F.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!nt(i))throw Error("`live` bindings can only contain a single expression")}render(i){return i}update(i,[e]){if(e===T||e===M)return e;let t=i.element,r=i.name;if(i.type===F.PROPERTY){if(e===t[r])return T}else if(i.type===F.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(r))return T}else if(i.type===F.ATTRIBUTE&&t.getAttribute(r)===e+"")return T;return st(i),e}});var St="Enter a valid value.",Ce=class extends R{static properties={routes:{type:Object},queryParams:{type:Array},missingParams:{type:Array},invalidParams:{type:Array},currentPath:{type:String,attribute:"current-path"},readAt:{type:String},mode:{type:String,reflect:!0},open:{type:Boolean,reflect:!0},_loading:{state:!0},_errors:{state:!0},_serverMissing:{state:!0}};static styles=Y`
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
  `;constructor(){super(),this.routes={},this.queryParams=[],this.missingParams=[],this.invalidParams=[],this.currentPath="/",this.readAt="",this.mode="pinned",this.open=!0,this._loading=!1,this._errors=new Set,this._serverMissing=new Set,this._edits=new Map,this._query=""}focusFirst(){var e=this;this.updateComplete.then(function(){var t=e.renderRoot.querySelector(".route-list a, .param-input, .apply-btn");t&&t.focus()})}willUpdate(e){e.has("open")&&(this.inert=!this.open),e.has("missingParams")&&(this._errors=new Set(this.missingParams),this._serverMissing=new Set(this.missingParams))}updateConfig(e){e.routes!==void 0&&(this.routes=e.routes),e.queryParams!==void 0&&(this.queryParams=e.queryParams),e.missingParams!==void 0&&(this.missingParams=e.missingParams),e.invalidParams!==void 0&&(this.invalidParams=e.invalidParams),e.currentPath!==void 0&&(this.currentPath=e.currentPath),this.readAt=e.readAt||"",this._edits=new Map,this._query=window.location.search,this.renderRoot.querySelectorAll(".param-input").forEach(function(t){t.validity.badInput&&(t.value="")})}setLoading(e){this._loading=e}render(){var e=Object.keys(this.routes).sort(),t=e.length>0,r=this.queryParams.length>0;this.hidden=!t&&!r;var n=new URLSearchParams(this._query);return C`
      ${this.readAt?C`<p class="read-at">Data read on <time datetime=${this.readAt}>${new Date(this.readAt).toLocaleString("en-GB",{dateStyle:"medium",timeStyle:"short"})}</time></p>`:""}
      ${t?this._renderNavigation(e):""}
      ${r?this._renderParams(n):""}
    `}_renderNavigation(e){return C`
      <div class="sitemap">
        <h3>Navigation</h3>
        <ul class="route-list">
          ${e.map(t=>{var r=this.routes[t]||t,n=t===this.currentPath;return C`
              <li class=${n?"active":""}>
                <a href=${t} @click=${o=>this._onRouteClick(o,t)}>${r}</a>
              </li>
            `})}
        </ul>
      </div>
    `}_renderParams(e){return C`
      <h3>Parameters</h3>
      ${this.queryParams.map(t=>this._renderParamGroup(t,e))}
      <button type="button" class="apply-btn"
        ?disabled=${this._loading}
        @click=${this._onApply}>
        ${this._loading?"Loading...":"Apply"}
      </button>
    `}_renderParamGroup(e,t){var r=t.get(e.name),n=null;e.type==="number_range"&&(n=t.get(e.name+"_max")),r===""&&!e.allowEmpty&&(r=null),r===null&&e.default!==void 0&&e.default!==null&&(r=e.default),r=r||"",n=n||"";var o=this._errors.has(e.name),c=o&&this._serverMissing.has(e.name),p=c&&this.invalidParams.find(x=>x.name===e.name),m="param-"+e.name,A=[e.description?m+"-desc":"",e.optionsFailed?m+"-options":"",o?m+"-error":""].filter(Boolean).join(" ");return C`
      <div class="param-group ${c?"missing":""}">
        <label class="param-label" for=${m}>
          ${e.label||e.name}${e.required?C`<span class="required" aria-hidden="true">*</span>`:""}
        </label>
        ${e.description?C`<p class="param-desc" id="${m}-desc">${e.description}</p>`:""}
        ${e.optionsFailed?C`<p class="param-desc param-options-failed" id="${m}-options">Options could not be loaded.</p>`:""}
        ${this._buildInput(e,r,n,o,A)}
        <p class="param-desc param-error" id="${m}-error" ?hidden=${!o}>${p?p.reason:St}</p>
      </div>
    `}_buildInput(e,t,r,n,o){var c=e.type||"string",p=e.options||{},m=n?" invalid":"",A="param-"+e.name,x=n?"true":"false",$=o||M,f=e.required?"true":M,y=this._edits.get(e.name)??t;switch(c){case"number":return C`<input type="number"
          class="param-input${m}" id=${A}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          min=${p.min??""} max=${p.max??""} step=${p.step??""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"number_range":{var _=e.label||e.name,E=this._edits.get(e.name+"_max")??r;if(p.min===void 0||p.max===void 0)return C`
            <div class="range-fields">
              <input type="number" class="param-input${m}"
                id=${A} aria-label="${_} minimum"
                name=${e.name} .value=${k(y)}
                data-required=${e.required} data-param=${e.name}
                aria-required=${f} aria-invalid=${x} aria-describedby=${$}
                placeholder=${e.default??""}
                min=${p.min??""} max=${p.max??""} step=${p.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
              <span class="range-sep">to</span>
              <input type="number" class="param-input"
                id="${A}-max" aria-label="${_} maximum"
                name="${e.name}_max" .value=${k(E)}
                data-required="false" data-param=${e.name}
                aria-describedby=${$}
                placeholder=${p.max??""}
                min=${p.min??""} max=${p.max??""} step=${p.step??""}
                @keypress=${this._onKeypress} @input=${this._onInputChange}>
            </div>`;var S=p.min,b=p.max,l=p.step!==void 0?p.step:1,h=(v,g)=>isNaN(parseFloat(v))?g:Math.min(Math.max(parseFloat(v),S),b),s=h(y,S),a=h(E,b);return C`
          <div class="range-slider-container">
            <div class="range-values">
              <span class="range-value">${s}</span>
              <span class="range-sep">\u2013</span>
              <span class="range-value">${a}</span>
            </div>
            <div class="dual-range">
              <input type="range" class="param-input range-slider range-min${m}"
                id=${A} aria-label="${_} minimum"
                name=${e.name}
                min=${S} max=${b} step=${l} .value=${k(String(s))}
                data-required=${e.required} data-param=${e.name}
                aria-invalid=${x} aria-describedby=${$}
                @input=${this._onRangeInput}>
              <input type="range" class="param-input range-slider range-max"
                id="${A}-max" aria-label="${_} maximum"
                name="${e.name}_max"
                min=${S} max=${b} step=${l} .value=${k(String(a))}
                data-required="false" data-param=${e.name}
                aria-describedby=${$}
                @input=${this._onRangeInput}>
            </div>
          </div>`}case"select":{var d=p.items||[],u=t===""||d.some(v=>v.value===t);return C`
          <select class="param-input param-select${m}" id=${A}
            name=${e.name} data-required=${e.required} data-param=${e.name}
            aria-required=${f} aria-invalid=${x} aria-describedby=${$}
            @keypress=${this._onKeypress} @input=${this._onInputChange}>
            <option value="" .selected=${k(y==="")}>${e.required?"Please choose":"-- Select --"}</option>
            ${u?"":C`<option value=${t} .selected=${k(y===t)}>${t} (not in the list)</option>`}
            ${d.map(v=>C`
              <option value=${v.value} .selected=${k(y===v.value)}>
                ${v.label||v.value}
              </option>
            `)}
          </select>`}case"date":return C`<input type="date" class="param-input${m}" id=${A}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;case"date_time":return C`<input type="datetime-local" class="param-input${m}" id=${A}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`;default:return C`<input type="text" class="param-input${m}" id=${A}
          name=${e.name} .value=${k(y)}
          data-required=${e.required} data-param=${e.name}
          aria-required=${f} aria-invalid=${x} aria-describedby=${$}
          placeholder=${e.default!=null?String(e.default):""}
          @keypress=${this._onKeypress} @input=${this._onInputChange}>`}}_onRouteClick(e,t){e.preventDefault(),this.dispatchEvent(new CustomEvent("bino-navigate",{detail:{path:t},bubbles:!0,composed:!0}))}_onKeypress(e){e.key==="Enter"&&this._onApply()}_onInputChange(e){var t=e.target.dataset.param;if(this._edits.set(e.target.name,e.target.value),this._serverMissing.has(t)){var r=new Set(this._serverMissing);r.delete(t),this._serverMissing=r}if(this._errors.has(t)){var n=new Set(this._errors);n.delete(t),this._errors=n}}_onRangeInput(e){var t=e.target.parentElement.querySelector(".range-min"),r=e.target.parentElement.querySelector(".range-max");parseFloat(t.value)>parseFloat(r.value)&&(e.target===t?t.value=r.value:r.value=t.value),this._onInputChange(e),this.requestUpdate()}_onApply(){var e=this.renderRoot.querySelectorAll(".param-input"),t=new URLSearchParams,r=!0,n=new Set;e.forEach(function(o){var c=o.name,p=o.value.trim(),m=o.dataset.required==="true";m&&!p?(n.add(o.dataset.param),r=!1):p&&t.set(c,p)}),this._errors=n,r&&this.dispatchEvent(new CustomEvent("bino-apply-params",{detail:{params:t},bubbles:!0,composed:!0}))}};customElements.define("bino-control-panel",Ce);var U=window.__binoServeConfig||{},fe=U.routes||{},ee=U.queryParams||[],j=U.missingParams||[],V=U.invalidParams||[],te=U.currentPath||"/",xt=U.currentURL||"/",Me=U.initialContextBase64||"";function me(){return window.location.pathname+window.location.search}var Te=class extends R{static properties={narrow:{type:Boolean,reflect:!0},sidebarOpen:{type:Boolean,reflect:!0,attribute:"sidebar-open"},chromeless:{type:Boolean,reflect:!0}};static styles=Y`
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
  `;constructor(){super(),this.narrow=!1,this.sidebarOpen=!0,this.chromeless=!1}render(){return C`
      <bino-control-panel id="panel"></bino-control-panel>
      <div id="outlet"><slot></slot></div>
      <div id="scrim" @click=${this._closeSidebar}></div>
      <button id="sidebar-toggle" type="button"
        aria-controls="panel"
        aria-expanded=${this.sidebarOpen?"true":"false"}
        aria-label=${this.sidebarOpen?"Close sidebar":"Open sidebar"}
        @click=${this._toggleSidebar}>
        ${this.sidebarOpen?C`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M5 5l10 10M15 5L5 15" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`:C`<svg width="20" height="20" viewBox="0 0 20 20" fill="none" aria-hidden="true">
              <path d="M3.5 5.5h13M3.5 10h13M3.5 14.5h13" stroke="currentColor" stroke-width="1.75" stroke-linecap="round"/>
            </svg>`}
      </button>
    `}firstUpdated(){this._controlPanel=this.renderRoot.querySelector("bino-control-panel"),this._outlet=this.renderRoot.getElementById("outlet"),this._fit=rt(this._outlet),this._shownURL=me(),this._controlPanel&&this._controlPanel.updateConfig({routes:fe,queryParams:ee,missingParams:j,invalidParams:V,currentPath:te,readAt:U.readAt}),this._syncChrome(),this._mq=window.matchMedia("(min-width: 1024px)"),this._mq.addEventListener("change",this._syncMode.bind(this)),this._syncMode(),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-apply-params",this._onApplyParams.bind(this)),this.addEventListener("bino-navigate",this._onNavigate.bind(this)),this._initContent()}_syncMode(){var e=this._mq.matches;this.narrow=!e,this.sidebarOpen=e,this._controlPanel&&(this._controlPanel.mode=e?"pinned":"drawer",this._controlPanel.open=this.sidebarOpen)}_syncChrome(){this.chromeless=Object.keys(fe).length===0&&ee.length===0}_toggleSidebar(){this.sidebarOpen=!this.sidebarOpen,this._controlPanel&&(this._controlPanel.open=this.sidebarOpen,this.narrow&&this.sidebarOpen&&this._controlPanel.focusFirst())}_closeSidebar(){if(this.sidebarOpen){this.sidebarOpen=!1,this._controlPanel&&(this._controlPanel.open=!1);var e=this.renderRoot.getElementById("sidebar-toggle");e&&e.focus()}}_onKeydown(e){e.key==="Escape"&&this.narrow&&this.sidebarOpen&&this._closeSidebar()}_initContent(){if(j&&j.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}var e=this;Promise.resolve().then(()=>(Pe(),tt)).then(function(t){t.waitForEngine().then(function(){e._injectInitialContent()})})}_injectInitialContent(){if(Me){var e=he(Me),t=new DOMParser;Ee(e,t),Me=null,this._fit.rebind()}}_showMissingParamsMessage(){var e=document.querySelector("bn-context");e&&e.remove();var t=this.querySelector(".bino-missing-params-banner");t&&t.remove();var r=document.createElement("div");r.className="bino-missing-params-banner";var n=V.length===0?"Required parameters missing":V.length===1?"This value cannot be used":"These values cannot be used";ue(C`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">
        <strong>${n}</strong>
        ${V.map(function(o){var c=ee.find(function(p){return p.name===o.name});return C`<p>${c.label||c.name}: "${o.value}" is not allowed. ${o.reason}</p>`})}
        ${j.length>V.length?C`<p>Please fill in the required fields marked with <span class="required">*</span> to view the report.</p>`:""}
      </div>`,r),this.appendChild(r)}_onApplyParams(e){this.narrow&&this._closeSidebar();var t=e.detail.params,r=te,n=t.toString();n&&(r+="?"+n),this._navigateTo(r)}_onNavigate(e){this.narrow&&this._closeSidebar();var t=e.detail.path;this._navigateTo(t)}_navigateTo(e){this._loadContent(e,!0)}_loadContent(e,t){var r=this,n=this._loadSeq=(this._loadSeq||0)+1;t||(this._urlAhead=!0);var o=document.querySelector("bn-context");o&&(o.style.opacity="0.5"),this._controlPanel&&this._controlPanel.setLoading(!0);var c=new DOMParser;fetch(e,{headers:{"X-Requested-With":"bino-serve"}}).then(function(p){return p.text().then(function(m){return{response:p,text:m}})}).then(function(p){if(n===r._loadSeq){var m=c.parseFromString(p.text,"text/html"),A=m.getElementById("bino-serve-config");if(!A)throw new Error("HTTP "+p.response.status);var x=A.textContent,$=x.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/),f={};if($&&$[1])try{f=JSON.parse($[1])}catch(u){console.error("bino: failed to parse config",u)}var y=f.missingParams||[],_=f.queryParams||[],E=f.currentPath||te,S=f.initialContextBase64||"";j=y,V=f.invalidParams||[],ee=_,te=E;var b=document.querySelector("bn-context");if(S){var l=he(S),h=c.parseFromString(l,"text/html"),s=h.querySelector("bn-context");if(s){if(b)b.replaceWith(s);else{var a=r.querySelector(".bino-missing-params-banner");a&&a.remove(),r.appendChild(s)}r._fit.rebind(),r._outlet.scrollTop=0}}else j.length>0&&(b&&b.remove(),r._showMissingParamsMessage(),r._outlet.scrollTop=0);t&&history.pushState(null,"",e);var d=m.querySelector("title");d&&(document.title=d.textContent),r._controlPanel&&(r._controlPanel.updateConfig({routes:fe,queryParams:ee,missingParams:j,invalidParams:V,currentPath:te,readAt:f.readAt}),r._controlPanel.setLoading(!1)),r._syncChrome(),r._shownURL=me(),r._urlAhead=!1}}).catch(function(p){if(n===r._loadSeq){if(console.error("bino: navigation failed",p),r._controlPanel&&r._controlPanel.setLoading(!1),t&&!r._urlAhead){o&&(o.style.opacity="1"),alert("Failed to load: "+p.message);return}r._showLoadError(p.message),r._urlAhead=!1}})}_showLoadError(e){var t=document.querySelector("bn-context");t&&t.remove();var r=this.querySelector(".bino-missing-params-banner");r&&r.remove();var n=document.createElement("div");n.className="bino-missing-params-banner",n.innerHTML='<div class="bino-missing-icon">\u26A0</div><div class="bino-missing-text"><strong>Failed to load this page</strong><p></p></div>',n.querySelector("p").textContent=e,this.appendChild(n),this._outlet.scrollTop=0,this._controlPanel&&(this._controlPanel.readAt=""),this._shownURL=null}};customElements.define("bino-serve-shell",Te);document.addEventListener("click",function(i){var e=i.target.closest("a[href]");if(e){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var r=new URL(t,window.location.origin),n=r.pathname;if(fe.hasOwnProperty(n)){i.preventDefault();var o=document.querySelector("bino-serve-shell");o&&o._navigateTo(n+r.search)}}}});window.addEventListener("popstate",function(){var i=document.querySelector("bino-serve-shell");i&&(i._urlAhead||i._shownURL!==me())&&i._loadContent(me(),!1)});history.replaceState(null,"",xt+window.location.hash);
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
