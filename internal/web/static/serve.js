var Ee=globalThis,ke=Ee.ShadowRoot&&(Ee.ShadyCSS===void 0||Ee.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,De=Symbol(),ct=new WeakMap,ue=class{constructor(e,t,i){if(this._$cssResult$=!0,i!==De)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(ke&&e===void 0){let i=t!==void 0&&t.length===1;i&&(e=ct.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),i&&ct.set(t,e))}return e}toString(){return this.cssText}},ft=r=>new ue(typeof r=="string"?r:r+"",void 0,De),C=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((i,n,s)=>i+(o=>{if(o._$cssResult$===!0)return o.cssText;if(typeof o=="number")return o;throw Error("Value passed to 'css' function must be a 'css' function result: "+o+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+r[s+1],r[0]);return new ue(t,r,De)},mt=(r,e)=>{if(ke)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let i=document.createElement("style"),n=Ee.litNonce;n!==void 0&&i.setAttribute("nonce",n),i.textContent=t.cssText,r.appendChild(i)}},ze=ke?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let i of e.cssRules)t+=i.cssText;return ft(t)})(r):r;var{is:oi,defineProperty:ai,getOwnPropertyDescriptor:li,getOwnPropertyNames:hi,getOwnPropertySymbols:di,getPrototypeOf:ui}=Object,Te=globalThis,gt=Te.trustedTypes,pi=gt?gt.emptyScript:"",ci=Te.reactiveElementPolyfillSupport,pe=(r,e)=>r,je={toAttribute(r,e){switch(e){case Boolean:r=r?pi:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},bt=(r,e)=>!oi(r,e),vt={attribute:!0,type:String,converter:je,reflect:!1,useDefault:!1,hasChanged:bt};Symbol.metadata??=Symbol("metadata"),Te.litPropertyMetadata??=new WeakMap;var V=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=vt){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let i=Symbol(),n=this.getPropertyDescriptor(e,i,t);n!==void 0&&ai(this.prototype,e,n)}}static getPropertyDescriptor(e,t,i){let{get:n,set:s}=li(this.prototype,e)??{get(){return this[t]},set(o){this[t]=o}};return{get:n,set(o){let u=n?.call(this);s?.call(this,o),this.requestUpdate(e,u,i)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??vt}static _$Ei(){if(this.hasOwnProperty(pe("elementProperties")))return;let e=ui(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(pe("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(pe("properties"))){let t=this.properties,i=[...hi(t),...di(t)];for(let n of i)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[i,n]of t)this.elementProperties.set(i,n)}this._$Eh=new Map;for(let[t,i]of this.elementProperties){let n=this._$Eu(t,i);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let i=new Set(e.flat(1/0).reverse());for(let n of i)t.unshift(ze(n))}else e!==void 0&&t.push(ze(e));return t}static _$Eu(e,t){let i=t.attribute;return i===!1?void 0:typeof i=="string"?i:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let i of t.keys())this.hasOwnProperty(i)&&(e.set(i,this[i]),delete this[i]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return mt(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,i){this._$AK(e,i)}_$ET(e,t){let i=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,i);if(n!==void 0&&i.reflect===!0){let s=(i.converter?.toAttribute!==void 0?i.converter:je).toAttribute(t,i.type);this._$Em=e,s==null?this.removeAttribute(n):this.setAttribute(n,s),this._$Em=null}}_$AK(e,t){let i=this.constructor,n=i._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let s=i.getPropertyOptions(n),o=typeof s.converter=="function"?{fromAttribute:s.converter}:s.converter?.fromAttribute!==void 0?s.converter:je;this._$Em=n;let u=o.fromAttribute(t,s.type);this[n]=u??this._$Ej?.get(n)??u,this._$Em=null}}requestUpdate(e,t,i,n=!1,s){if(e!==void 0){let o=this.constructor;if(n===!1&&(s=this[e]),i??=o.getPropertyOptions(e),!((i.hasChanged??bt)(s,t)||i.useDefault&&i.reflect&&s===this._$Ej?.get(e)&&!this.hasAttribute(o._$Eu(e,i))))return;this.C(e,t,i)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:i,reflect:n,wrapped:s},o){i&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,o??t??this[e]),s!==!0||o!==void 0)||(this._$AL.has(e)||(this.hasUpdated||i||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,s]of this._$Ep)this[n]=s;this._$Ep=void 0}let i=this.constructor.elementProperties;if(i.size>0)for(let[n,s]of i){let{wrapped:o}=s,u=this[n];o!==!0||this._$AL.has(n)||u===void 0||this.C(n,void 0,s,u)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(i=>i.hostUpdate?.()),this.update(t)):this._$EM()}catch(i){throw e=!1,this._$EM(),i}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};V.elementStyles=[],V.shadowRootOptions={mode:"open"},V[pe("elementProperties")]=new Map,V[pe("finalized")]=new Map,ci?.({ReactiveElement:V}),(Te.reactiveElementVersions??=[]).push("2.1.2");var We=globalThis,_t=r=>r,Me=We.trustedTypes,yt=Me?Me.createPolicy("lit-html",{createHTML:r=>r}):void 0,Ke="$lit$",W=`lit$${Math.random().toFixed(9).slice(2)}$`,Ye="?"+W,fi=`<${Ye}>`,Z=document,fe=()=>Z.createComment(""),me=r=>r===null||typeof r!="object"&&typeof r!="function",Qe=Array.isArray,Et=r=>Qe(r)||typeof r?.[Symbol.iterator]=="function",Ve=`[ 	
\f\r]`,ce=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,xt=/-->/g,wt=/>/g,X=RegExp(`>|${Ve}(?:([^\\s"'>=/]+)(${Ve}*=${Ve}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),$t=/'/g,At=/"/g,kt=/^(?:script|style|textarea|title)$/i,Xe=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),p=Xe(1),U=Xe(2),Fi=Xe(3),q=Symbol.for("lit-noChange"),S=Symbol.for("lit-nothing"),St=new WeakMap,G=Z.createTreeWalker(Z,129);function Tt(r,e){if(!Qe(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return yt!==void 0?yt.createHTML(e):e}var Mt=(r,e)=>{let t=r.length-1,i=[],n,s=e===2?"<svg>":e===3?"<math>":"",o=ce;for(let u=0;u<t;u++){let h=r[u],b,m,v=-1,_=0;for(;_<h.length&&(o.lastIndex=_,m=o.exec(h),m!==null);)_=o.lastIndex,o===ce?m[1]==="!--"?o=xt:m[1]!==void 0?o=wt:m[2]!==void 0?(kt.test(m[2])&&(n=RegExp("</"+m[2],"g")),o=X):m[3]!==void 0&&(o=X):o===X?m[0]===">"?(o=n??ce,v=-1):m[1]===void 0?v=-2:(v=o.lastIndex-m[2].length,b=m[1],o=m[3]===void 0?X:m[3]==='"'?At:$t):o===At||o===$t?o=X:o===xt||o===wt?o=ce:(o=X,n=void 0);let k=o===X&&r[u+1].startsWith("/>")?" ":"";s+=o===ce?h+fi:v>=0?(i.push(b),h.slice(0,v)+Ke+h.slice(v)+W+k):h+W+(v===-2?u:k)}return[Tt(r,s+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),i]},ge=class r{constructor({strings:e,_$litType$:t},i){let n;this.parts=[];let s=0,o=0,u=e.length-1,h=this.parts,[b,m]=Mt(e,t);if(this.el=r.createElement(b,i),G.currentNode=this.el.content,t===2||t===3){let v=this.el.content.firstChild;v.replaceWith(...v.childNodes)}for(;(n=G.nextNode())!==null&&h.length<u;){if(n.nodeType===1){if(n.hasAttributes())for(let v of n.getAttributeNames())if(v.endsWith(Ke)){let _=m[o++],k=n.getAttribute(v).split(W),$=/([.?@])?(.*)/.exec(_);h.push({type:1,index:s,name:$[2],strings:k,ctor:$[1]==="."?Re:$[1]==="?"?Ce:$[1]==="@"?Le:ee}),n.removeAttribute(v)}else v.startsWith(W)&&(h.push({type:6,index:s}),n.removeAttribute(v));if(kt.test(n.tagName)){let v=n.textContent.split(W),_=v.length-1;if(_>0){n.textContent=Me?Me.emptyScript:"";for(let k=0;k<_;k++)n.append(v[k],fe()),G.nextNode(),h.push({type:2,index:++s});n.append(v[_],fe())}}}else if(n.nodeType===8)if(n.data===Ye)h.push({type:2,index:s});else{let v=-1;for(;(v=n.data.indexOf(W,v+1))!==-1;)h.push({type:7,index:s}),v+=W.length-1}s++}}static createElement(e,t){let i=Z.createElement("template");return i.innerHTML=e,i}};function J(r,e,t=r,i){if(e===q)return e;let n=i!==void 0?t._$Co?.[i]:t._$Cl,s=me(e)?void 0:e._$litDirective$;return n?.constructor!==s&&(n?._$AO?.(!1),s===void 0?n=void 0:(n=new s(r),n._$AT(r,t,i)),i!==void 0?(t._$Co??=[])[i]=n:t._$Cl=n),n!==void 0&&(e=J(r,n._$AS(r,e.values),n,i)),e}var Pe=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:i}=this._$AD,n=(e?.creationScope??Z).importNode(t,!0);G.currentNode=n;let s=G.nextNode(),o=0,u=0,h=i[0];for(;h!==void 0;){if(o===h.index){let b;h.type===2?b=new re(s,s.nextSibling,this,e):h.type===1?b=new h.ctor(s,h.name,h.strings,this,e):h.type===6&&(b=new Oe(s,this,e)),this._$AV.push(b),h=i[++u]}o!==h?.index&&(s=G.nextNode(),o++)}return G.currentNode=Z,n}p(e){let t=0;for(let i of this._$AV)i!==void 0&&(i.strings!==void 0?(i._$AI(e,i,t),t+=i.strings.length-2):i._$AI(e[t])),t++}},re=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,i,n){this.type=2,this._$AH=S,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=i,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=J(this,e,t),me(e)?e===S||e==null||e===""?(this._$AH!==S&&this._$AR(),this._$AH=S):e!==this._$AH&&e!==q&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Et(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==S&&me(this._$AH)?this._$AA.nextSibling.data=e:this.T(Z.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:i}=e,n=typeof i=="number"?this._$AC(e):(i.el===void 0&&(i.el=ge.createElement(Tt(i.h,i.h[0]),this.options)),i);if(this._$AH?._$AD===n)this._$AH.p(t);else{let s=new Pe(n,this),o=s.u(this.options);s.p(t),this.T(o),this._$AH=s}}_$AC(e){let t=St.get(e.strings);return t===void 0&&St.set(e.strings,t=new ge(e)),t}k(e){Qe(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,i,n=0;for(let s of e)n===t.length?t.push(i=new r(this.O(fe()),this.O(fe()),this,this.options)):i=t[n],i._$AI(s),n++;n<t.length&&(this._$AR(i&&i._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let i=_t(e).nextSibling;_t(e).remove(),e=i}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},ee=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,i,n,s){this.type=1,this._$AH=S,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=s,i.length>2||i[0]!==""||i[1]!==""?(this._$AH=Array(i.length-1).fill(new String),this.strings=i):this._$AH=S}_$AI(e,t=this,i,n){let s=this.strings,o=!1;if(s===void 0)e=J(this,e,t,0),o=!me(e)||e!==this._$AH&&e!==q,o&&(this._$AH=e);else{let u=e,h,b;for(e=s[0],h=0;h<s.length-1;h++)b=J(this,u[i+h],t,h),b===q&&(b=this._$AH[h]),o||=!me(b)||b!==this._$AH[h],b===S?e=S:e!==S&&(e+=(b??"")+s[h+1]),this._$AH[h]=b}o&&!n&&this.j(e)}j(e){e===S?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Re=class extends ee{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===S?void 0:e}},Ce=class extends ee{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==S)}},Le=class extends ee{constructor(e,t,i,n,s){super(e,t,i,n,s),this.type=5}_$AI(e,t=this){if((e=J(this,e,t,0)??S)===q)return;let i=this._$AH,n=e===S&&i!==S||e.capture!==i.capture||e.once!==i.once||e.passive!==i.passive,s=e!==S&&(i===S||n);n&&this.element.removeEventListener(this.name,this,i),s&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Oe=class{constructor(e,t,i){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=i}get _$AU(){return this._$AM._$AU}_$AI(e){J(this,e)}},Pt={M:Ke,P:W,A:Ye,C:1,L:Mt,R:Pe,D:Et,V:J,I:re,H:ee,N:Ce,U:Le,B:Re,F:Oe},mi=We.litHtmlPolyfillSupport;mi?.(ge,re),(We.litHtmlVersions??=[]).push("3.3.2");var Be=(r,e,t)=>{let i=t?.renderBefore??e,n=i._$litPart$;if(n===void 0){let s=t?.renderBefore??null;i._$litPart$=n=new re(e.insertBefore(fe(),s),s,void 0,t??{})}return n._$AI(r),n};var Ge=globalThis,R=class extends V{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Be(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return q}};R._$litElement$=!0,R.finalized=!0,Ge.litElementHydrateSupport?.({LitElement:R});var gi=Ge.litElementPolyfillSupport;gi?.({LitElement:R});(Ge.litElementVersions??=[]).push("4.2.2");var I={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},ne=r=>(...e)=>({_$litDirective$:r,values:e}),Y=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,i){this._$Ct=e,this._$AM=t,this._$Ci=i}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var Rt="important",vi=" !"+Rt,se=ne(class extends Y{constructor(r){if(super(r),r.type!==I.ATTRIBUTE||r.name!=="style"||r.strings?.length>2)throw Error("The `styleMap` directive must be used in the `style` attribute and must be the only part in the attribute.")}render(r){return Object.keys(r).reduce((e,t)=>{let i=r[t];return i==null?e:e+`${t=t.includes("-")?t:t.replace(/(?:^(webkit|moz|ms|o)|)(?=[A-Z])/g,"-$&").toLowerCase()}:${i};`},"")}update(r,[e]){let{style:t}=r.element;if(this.ft===void 0)return this.ft=new Set(Object.keys(e)),this.render(e);for(let i of this.ft)e[i]==null&&(this.ft.delete(i),i.includes("-")?t.removeProperty(i):t[i]=null);for(let i in e){let n=e[i];if(n!=null){this.ft.add(i);let s=typeof n=="string"&&n.endsWith(vi);i.includes("-")||s?t.setProperty(i,s?n.slice(0,-11):n,s?Rt:""):t[i]=n}}return q}});var bi=(function(){"use strict";let r=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:r,afterNodeAdded:r,beforeNodeMorphed:r,afterNodeMorphed:r,beforeNodeRemoved:r,afterNodeRemoved:r,beforeAttributeUpdated:r},head:{style:"merge",shouldPreserve:_=>_.getAttribute("im-preserve")==="true",shouldReAppend:_=>_.getAttribute("im-re-append")==="true",shouldRemove:r,afterHeadMorphed:r},restoreFocus:!0};function t(_,k,$={}){_=m(_);let T=v(k),M=b(_,T,$),A=n(M,()=>u(M,_,T,d=>d.morphStyle==="innerHTML"?(s(d,_,T),Array.from(_.childNodes)):i(d,_,T)));return M.pantry.remove(),A}function i(_,k,$){let T=v(k);return s(_,T,$,k,k.nextSibling),Array.from(T.childNodes)}function n(_,k){if(!_.config.restoreFocus)return k();let $=document.activeElement;if(!($ instanceof HTMLInputElement||$ instanceof HTMLTextAreaElement))return k();let{id:T,selectionStart:M,selectionEnd:A}=$,d=k();return T&&T!==document.activeElement?.getAttribute("id")&&($=_.target.querySelector(`[id="${T}"]`),$?.focus()),$&&!$.selectionEnd&&A&&$.setSelectionRange(M,A),d}let s=(function(){function _(a,l,f,c=null,y=null){l instanceof HTMLTemplateElement&&f instanceof HTMLTemplateElement&&(l=l.content,f=f.content),c||=l.firstChild;for(let w of f.childNodes){if(c&&c!=y){let P=$(a,w,c,y);if(P){P!==c&&M(a,c,P),o(P,w,a),c=P.nextSibling;continue}}if(w instanceof Element){let P=w.getAttribute("id");if(a.persistentIds.has(P)){let j=A(l,P,c,a);o(j,w,a),c=j.nextSibling;continue}}let E=k(l,w,c,a);E&&(c=E.nextSibling)}for(;c&&c!=y;){let w=c;c=c.nextSibling,T(a,w)}}function k(a,l,f,c){if(c.callbacks.beforeNodeAdded(l)===!1)return null;if(c.idMap.has(l)){let y=document.createElement(l.tagName);return a.insertBefore(y,f),o(y,l,c),c.callbacks.afterNodeAdded(y),y}else{let y=document.importNode(l,!0);return a.insertBefore(y,f),c.callbacks.afterNodeAdded(y),y}}let $=(function(){function a(c,y,w,E){let P=null,j=y.nextSibling,pt=0,F=w;for(;F&&F!=E;){if(f(F,y)){if(l(c,F,y))return F;P===null&&(c.idMap.has(F)||(P=F))}if(P===null&&j&&f(F,j)&&(pt++,j=j.nextSibling,pt>=2&&(P=void 0)),c.activeElementAndParents.includes(F))break;F=F.nextSibling}return P||null}function l(c,y,w){let E=c.idMap.get(y),P=c.idMap.get(w);if(!P||!E)return!1;for(let j of E)if(P.has(j))return!0;return!1}function f(c,y){let w=c,E=y;return w.nodeType===E.nodeType&&w.tagName===E.tagName&&(!w.getAttribute?.("id")||w.getAttribute?.("id")===E.getAttribute?.("id"))}return a})();function T(a,l){if(a.idMap.has(l))g(a.pantry,l,null);else{if(a.callbacks.beforeNodeRemoved(l)===!1)return;l.parentNode?.removeChild(l),a.callbacks.afterNodeRemoved(l)}}function M(a,l,f){let c=l;for(;c&&c!==f;){let y=c;c=c.nextSibling,T(a,y)}return c}function A(a,l,f,c){let y=c.target.getAttribute?.("id")===l&&c.target||c.target.querySelector(`[id="${l}"]`)||c.pantry.querySelector(`[id="${l}"]`);return d(y,c),g(a,y,f),y}function d(a,l){let f=a.getAttribute("id");for(;a=a.parentNode;){let c=l.idMap.get(a);c&&(c.delete(f),c.size||l.idMap.delete(a))}}function g(a,l,f){if(a.moveBefore)try{a.moveBefore(l,f)}catch{a.insertBefore(l,f)}else a.insertBefore(l,f)}return _})(),o=(function(){function _(d,g,a){return a.ignoreActive&&d===document.activeElement?null:(a.callbacks.beforeNodeMorphed(d,g)===!1||(d instanceof HTMLHeadElement&&a.head.ignore||(d instanceof HTMLHeadElement&&a.head.style!=="morph"?h(d,g,a):(k(d,g,a),A(d,a)||s(a,d,g))),a.callbacks.afterNodeMorphed(d,g)),d)}function k(d,g,a){let l=g.nodeType;if(l===1){let f=d,c=g,y=f.attributes,w=c.attributes;for(let E of w)M(E.name,f,"update",a)||f.getAttribute(E.name)!==E.value&&f.setAttribute(E.name,E.value);for(let E=y.length-1;0<=E;E--){let P=y[E];if(P&&!c.hasAttribute(P.name)){if(M(P.name,f,"remove",a))continue;f.removeAttribute(P.name)}}A(f,a)||$(f,c,a)}(l===8||l===3)&&d.nodeValue!==g.nodeValue&&(d.nodeValue=g.nodeValue)}function $(d,g,a){if(d instanceof HTMLInputElement&&g instanceof HTMLInputElement&&g.type!=="file"){let l=g.value,f=d.value;T(d,g,"checked",a),T(d,g,"disabled",a),g.hasAttribute("value")?f!==l&&(M("value",d,"update",a)||(d.setAttribute("value",l),d.value=l)):M("value",d,"remove",a)||(d.value="",d.removeAttribute("value"))}else if(d instanceof HTMLOptionElement&&g instanceof HTMLOptionElement)T(d,g,"selected",a);else if(d instanceof HTMLTextAreaElement&&g instanceof HTMLTextAreaElement){let l=g.value,f=d.value;if(M("value",d,"update",a))return;l!==f&&(d.value=l),d.firstChild&&d.firstChild.nodeValue!==l&&(d.firstChild.nodeValue=l)}}function T(d,g,a,l){let f=g[a],c=d[a];if(f!==c){let y=M(a,d,"update",l);y||(d[a]=g[a]),f?y||d.setAttribute(a,""):M(a,d,"remove",l)||d.removeAttribute(a)}}function M(d,g,a,l){return d==="value"&&l.ignoreActiveValue&&g===document.activeElement?!0:l.callbacks.beforeAttributeUpdated(d,g,a)===!1}function A(d,g){return!!g.ignoreActiveValue&&d===document.activeElement&&d!==document.body}return _})();function u(_,k,$,T){if(_.head.block){let M=k.querySelector("head"),A=$.querySelector("head");if(M&&A){let d=h(M,A,_);return Promise.all(d).then(()=>{let g=Object.assign(_,{head:{block:!1,ignore:!0}});return T(g)})}}return T(_)}function h(_,k,$){let T=[],M=[],A=[],d=[],g=new Map;for(let l of k.children)g.set(l.outerHTML,l);for(let l of _.children){let f=g.has(l.outerHTML),c=$.head.shouldReAppend(l),y=$.head.shouldPreserve(l);f||y?c?M.push(l):(g.delete(l.outerHTML),A.push(l)):$.head.style==="append"?c&&(M.push(l),d.push(l)):$.head.shouldRemove(l)!==!1&&M.push(l)}d.push(...g.values());let a=[];for(let l of d){let f=document.createRange().createContextualFragment(l.outerHTML).firstChild;if($.callbacks.beforeNodeAdded(f)!==!1){if("href"in f&&f.href||"src"in f&&f.src){let c,y=new Promise(function(w){c=w});f.addEventListener("load",function(){c()}),a.push(y)}_.appendChild(f),$.callbacks.afterNodeAdded(f),T.push(f)}}for(let l of M)$.callbacks.beforeNodeRemoved(l)!==!1&&(_.removeChild(l),$.callbacks.afterNodeRemoved(l));return $.head.afterHeadMorphed(_,{added:T,kept:A,removed:M}),a}let b=(function(){function _(a,l,f){let{persistentIds:c,idMap:y}=d(a,l),w=k(f),E=w.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(E))throw`Do not understand how to morph style ${E}`;return{target:a,newContent:l,config:w,morphStyle:E,ignoreActive:w.ignoreActive,ignoreActiveValue:w.ignoreActiveValue,restoreFocus:w.restoreFocus,idMap:y,persistentIds:c,pantry:$(),activeElementAndParents:T(a),callbacks:w.callbacks,head:w.head}}function k(a){let l=Object.assign({},e);return Object.assign(l,a),l.callbacks=Object.assign({},e.callbacks,a.callbacks),l.head=Object.assign({},e.head,a.head),l}function $(){let a=document.createElement("div");return a.hidden=!0,document.body.insertAdjacentElement("afterend",a),a}function T(a){let l=[],f=document.activeElement;if(f?.tagName!=="BODY"&&a.contains(f))for(;f&&(l.push(f),f!==a);)f=f.parentElement;return l}function M(a){let l=Array.from(a.querySelectorAll("[id]"));return a.getAttribute?.("id")&&l.push(a),l}function A(a,l,f,c){for(let y of c){let w=y.getAttribute("id");if(l.has(w)){let E=y;for(;E;){let P=a.get(E);if(P==null&&(P=new Set,a.set(E,P)),P.add(w),E===f)break;E=E.parentElement}}}}function d(a,l){let f=M(a),c=M(l),y=g(f,c),w=new Map;A(w,y,a,f);let E=l.__idiomorphRoot||l;return A(w,y,E,c),{persistentIds:y,idMap:w}}function g(a,l){let f=new Set,c=new Map;for(let{id:w,tagName:E}of a)c.has(w)?f.add(w):c.set(w,E);let y=new Set;for(let{id:w,tagName:E}of l)y.has(w)?f.add(w):c.get(w)===E&&y.add(w);for(let w of f)y.delete(w);return y}return _})(),{normalizeElement:m,normalizeParent:v}=(function(){let _=new WeakSet;function k(A){return A instanceof Document?A.documentElement:A}function $(A){if(A==null)return document.createElement("div");if(typeof A=="string")return $(M(A));if(_.has(A))return A;if(A instanceof Node){if(A.parentNode)return new T(A);{let d=document.createElement("div");return d.append(A),d}}else{let d=document.createElement("div");for(let g of[...A])d.append(g);return d}}class T{constructor(d){this.originalNode=d,this.realParentNode=d.parentNode,this.previousSibling=d.previousSibling,this.nextSibling=d.nextSibling}get childNodes(){let d=[],g=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;g&&g!=this.nextSibling;)d.push(g),g=g.nextSibling;return d}querySelectorAll(d){return this.childNodes.reduce((g,a)=>{if(a instanceof Element){a.matches(d)&&g.push(a);let l=a.querySelectorAll(d);for(let f=0;f<l.length;f++)g.push(l[f])}return g},[])}insertBefore(d,g){return this.realParentNode.insertBefore(d,g)}moveBefore(d,g){return this.realParentNode.moveBefore(d,g)}get __idiomorphRoot(){return this.originalNode}}function M(A){let d=new DOMParser,g=A.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(g.match(/<\/html>/)||g.match(/<\/head>/)||g.match(/<\/body>/)){let a=d.parseFromString(A,"text/html");if(g.match(/<\/html>/))return _.add(a),a;{let l=a.firstChild;return l&&_.add(l),l}}else{let l=d.parseFromString("<body><template>"+A+"</template></body>","text/html").body.querySelector("template").content;return _.add(l),l}}return{normalizeElement:k,normalizeParent:$}})();return{morph:t,defaults:e}})();function Ct(r){if(!r)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(r),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function Lt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Ot(r){var e=!1,t=0;function i(){e||(e=!0,setTimeout(function(){e=!1,n().length&&(clearTimeout(t),t=setTimeout(function(){document.querySelectorAll("bn-context").forEach(s)},150))},0))}function n(){return Array.from(document.querySelectorAll("bn-context")).filter(o)}function s(m){m.style.textRendering="geometricPrecision",m.offsetWidth,m.style.textRendering=""}function o(m){var v=getComputedStyle(m),_=m.clientWidth-parseFloat(v.paddingLeft)-parseFloat(v.paddingRight);if(_<=0)return!1;var k=m.classList.contains("bino-paged"),$=m.clientHeight-parseFloat(v.paddingTop)-parseFloat(v.paddingBottom),T=m.querySelectorAll(":scope > bn-layout-page"),M=!1,A=!1;return T.forEach(function(d){var g=d.offsetWidth,a=d.offsetHeight;if(!(g<=0)){var l=Math.min(1,_/g,k?$/a:1),f=d.style.getPropertyValue("--bino-fit-scale");M||=f!==String(l),A||=!f,d.style.setProperty("--bino-fit-scale",String(l)),d.style.setProperty("--bino-fit-w",g+"px"),d.style.setProperty("--bino-fit-h",a+"px");var c=Math.min(T[0].offsetWidth/g,T[0].offsetHeight/a);d.style.setProperty("--bino-print-zoom",String(c<1?c*.99:1))}}),A&&s(m),M}var u=new ResizeObserver(i);u.observe(r);var h=new ResizeObserver(i);function b(){h.disconnect(),document.querySelectorAll("bn-context > bn-layout-page, bn-context.bino-paged").forEach(function(m){h.observe(m)}),n().forEach(s)}return{rebind:b,schedule:i}}function te(r,e){return new Promise(function(t){var i=Ht(r);function n(){var{quiet:s,time:o}=i(),u=r.querySelector("bn-layout-page");s>=60&&(!u||u.offsetWidth>0)||o>=2e3||e?.aborted?t():setTimeout(n,16)}n()})}function qt(r,e){return new Promise(function(t){var i=Ht(r),n=0;function s(){var{quiet:o,time:u,loads:h,hasEmpty:b}=i();(h||b&&u<1e4||_i(r.parentElement))&&(n=u);var m=u-n;e.aborted||r.offsetWidth>0&&(Math.min(o,m)>=120||m>=2e3)?t():setTimeout(function(){requestAnimationFrame(s)},u<2e3?0:250)}s()})}function Ut(){window.componentRegisterIsRenderedResult=!1,window.componentRegisterFailures=[]}function _i(r){return!!r?.querySelector("bn-dataset[src], bn-datasource[src]")&&!window.componentRegisterIsRenderedResult&&!window.componentRegisterFailures?.length}function Ht(r){var e=performance.now(),t=e,i=[];return function(){var n=performance.now(),{geometry:s,loads:o,hasEmpty:u}=yi(r);return(o||s.length!==i.length||s.some(function(h,b){return h!==i[b]}))&&(i=s,t=n),{quiet:n-t,time:n-e,loads:o,hasEmpty:u}}}function yi(r){var e=r.getBoundingClientRect(),t=[],i=document.fonts.status==="loading",n=!1;function s(o){o.querySelectorAll("*").forEach(function(u){var h=u.getBoundingClientRect();t.push(Math.round((h.x-e.x)*100),Math.round((h.y-e.y)*100),Math.round(h.width*100),Math.round(h.height*100)),(u.complete===!1||u.componentOnReady&&!u.classList.contains("hydrated"))&&(i=!0),xi(u)&&!Bt(u)&&!Bt(u.shadowRoot)&&(n=!0),u.shadowRoot&&s(u.shadowRoot)})}return s(r),r.shadowRoot&&s(r.shadowRoot),{geometry:t,loads:i,hasEmpty:n}}function xi(r){return r.localName.includes("-")&&!/^(bn|bino)-/.test(r.localName)}function Bt(r){return Array.from(r?.childNodes||[]).some(function(e){return e.localName?!/^(style|script|slot)$/.test(e.localName):e.nodeType===Node.TEXT_NODE&&!!e.data.trim()})}function ve(r){return r?"#page="+(r+1):""}var qe=class{constructor(e,t){this.report=e,this.paged=!1,this.at=0,this._pages=Array.from(e.querySelectorAll(":scope > bn-layout-page")),this._contents=new Map,this._isMarked=!1,this._onDrawn=t,Ut()}get count(){return this._pages.length}get waiting(){return this._pages.filter(Nt).length}pageOf(e){var t=/^#page=(\d+)$/.exec(e);if(t)return Math.max(0,Math.min(Number(t[1]),this.count)-1);var i=wi(e),n=i?this._pages.findIndex(s=>Ft(s,i)||Ft(this._contents.get(s),i)):0;return Math.max(0,n)}mostIn(e){var t=this._pages.map(function(i){var n=i.getBoundingClientRect();return Math.min(n.bottom,e.bottom)-Math.max(n.top,e.top)});return t.indexOf(Math.max(...t))}element(e){return this._pages[e]}setPaged(e){this.paged=e&&this.count>1,this.paged&&!this._isMarked&&(this._isMarked=!0,this._pages.forEach(t=>{if(t.classList.add("bino-waits"),this.report.ownerDocument!==document){var i=document.createDocumentFragment();i.append(...t.childNodes),this._contents.set(t,i)}})),this.report.classList.toggle("bino-paged",this.paged),delete this.report.dataset.turned,this.paged?this.show(this.at):this._pages.forEach(this._fill,this)}show(e){e!==this.at&&(this.report.dataset.turned=e>this.at?"on":"back"),this.at=e,this._pages.forEach(function(t,i){t.classList.toggle("bino-current",i===e)}),this._fill(this._pages[e])}async drawRest(){this.stop();for(var e=this._stop=new AbortController,t=this._pages.filter(Nt);t.length&&!e.signal.aborted;){var i=t.reduce((s,o)=>this._distance(o)<this._distance(s)?o:s);t.splice(t.indexOf(i),1);var n=this._fill(i)||i===this._pages[this.at];this._waitFor(i,e.signal),n&&await te(i,e.signal)}}stop(){this._stop?.abort()}async _waitFor(e,t){await qt(e,t),!t.aborted&&(e.classList.remove("bino-waits"),this._onDrawn())}_distance(e){var t=this._pages.indexOf(e)-this.at;return t<0?-t+.5:t}_fill(e){var t=this._contents.get(e);return t?(this._contents.delete(e),e.append(t),!0):!1}};function Nt(r){return r.classList.contains("bino-waits")}function wi(r){try{return decodeURIComponent(r.slice(1))}catch{return""}}function Ft(r,e){if(!r)return!1;var t='[id="'+CSS.escape(e)+'"]';return!!r.querySelector(t)||Array.from(r.querySelectorAll("bn-text[value]")).some(function(i){var n=document.createElement("template");return n.innerHTML=i.getAttribute("value"),!!n.content.querySelector(t)})}function z(r){return r.type==="number_range"?[r.name,r.name+"_max"]:[r.name]}function K(r,e){var t=new URLSearchParams(r),i=new URLSearchParams;return e.forEach(function(n){t.getAll(n).forEach(function(s){i.append(n,s)})}),i.toString()}function be(r,e,t){var i=new URLSearchParams(e);return Object.entries(t).forEach(function([n,s]){i.delete(n),(s||[]).forEach(function(o){i.append(n,o)})}),K(i,r)}function Dt(r){return(r.multiple?r.defaults||[]:[r.default??""]).filter(Boolean)}function ie(r,e){var t=new URLSearchParams(e).getAll(r.name);r.multiple||(t=t.slice(0,1));var i=t.filter(Boolean);return!i.length&&!(t.length&&r.allowEmpty)&&(i=Dt(r)),[...new Set(i)]}function ae(r,e){return new URLSearchParams(e).get(r.name+"_max")||""}function Ue(r,e){return r.required&&!ie(r,e).length}function _e(r){return r.type==="number_range"&&r.options?.min!==void 0&&r.options?.max!==void 0}function He(r,e,t){var{min:i,max:n}=r.options,s=function(o,u){var h=parseFloat(o);return isNaN(h)?u:Math.min(Math.max(h,i),n)};return[s(e,i),s(t,n)]}function Ne(r,e,t){var i=(r.options?.items||[]).filter(function(s){return s.value||!r.multiple}),n=e.filter(function(s){return!i.some(function(o){return o.value===s})});return n.map(function(s){return{value:s,label:s+(r.optionsFailed?"":" ("+t.notListed+")")}}).concat(i.map(function(s){return{value:s.value,label:s.label||s.value}}))}function ye(r){return r.label||r.name}function oe(r,e,t,i){var n=[e[0]||"",t];if(_e(r)&&(n=He(r,...n).map(String)),r.type==="number_range"){var[s,o]=n.map(i.number);return!s&&!o?i.empty:o?s?s+" "+i.to+" "+o:i.to+" "+o:i.from+" "+s}if(r.type==="select"){var u=Ne(r,e,i);return e.length?e.map(function(b){return u.find(function(m){return m.value===b}).label}).join(", "):u.find(function(b){return!b.value})?.label||i.none}if(!e.length)return i.empty;if(r.type==="number")return i.number(e[0]);var h=r.type==="date"?new Date(e[0]+"T00:00"):r.type==="date_time"?new Date(e[0]):NaN;return isNaN(h)||new Date(e[0].slice(0,10)).getUTCDate()!==Number(e[0].slice(8,10))?e[0]:h.toLocaleString(i.locale,r.type==="date"?{dateStyle:"medium"}:{dateStyle:"medium",timeStyle:"short"})}function $i(r,e){var[t,i]=[e,""].map(function(n){var s=ie(r,n);if(r.type!=="number_range")return s.sort();var o=[s[0]||"",ae(r,n)];return _e(r)?He(r,...o):o});return t.join(`
`)===i.join(`
`)}var It=3;function zt(r,e,t,i){return r.filter(function(n){return!t[n.name]&&!$i(n,e)}).flatMap(function(n){var s=ie(n,e),o=ye(n)+": ",u=Object.fromEntries(z(n).map(function(m){return[m,null]})),h=!n.required;if(n.type!=="select"||!s.length||s.length>It){var b=o+(s.length>It?i.chosen(s.length):oe(n,s,ae(n,e),i));return[{param:n.name,text:b,name:b,changes:h?u:null}]}return n.multiple&&n.allowEmpty&&Dt(n).length&&(u={[n.name]:[""]}),s.map(function(m){var v=oe(n,[m],"",i),_=s.filter(function(k){return k!==m});return{param:n.name,text:v,name:o+v,changes:_.length?{[n.name]:_}:h?u:null}})})}function jt(r,e){var t=r.filter(function(i){return!i.required&&!e[i.name]}).flatMap(z);return Object.fromEntries(t.map(function(i){return[i,null]}))}function H(r){return U`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${r}</svg>`}var O={sidebar:H(U`<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M9 4.5v15"/>`),menu:H(U`<path d="M4 6.5h16M4 12h16M4 17.5h16"/>`),close:H(U`<path d="M6 6l12 12M18 6L6 18"/>`),filter:H(U`<path d="M4 5h16l-6.2 7.4V19l-3.6-2v-4.6z"/>`),lock:H(U`<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`),down:H(U`<path d="M6 9.5l6 6 6-6"/>`),check:H(U`<path d="M5 12.5l4.5 4.5L19 7.5"/>`),less:H(U`<path d="M5.5 12h13"/>`),previous:H(U`<path d="M14.5 5l-7 7 7 7"/>`),next:H(U`<path d="M9.5 5l7 7-7 7"/>`),fluent:H(U`<path d="M5 4h14v6H5zM5 14h14v6H5z"/>`),paged:H(U`<path d="M5 4h14v16H5z"/>`),more:H(U`<path d="M5.5 12h13M12 5.5v13"/>`)};var Ai={locale:"en-GB",number:function(r){return r},sidebar:"Menu and filters",fold:"Fold the sidebar",unfold:"Open the sidebar",openSheet:"Open menu and filters",close:"Close",menu:"Pages",filters:"Filters",openFilters:function(r){return"Open the filters"+(r?", "+r+" active":"")},readAt:"Data read on",chosen:function(r){return r+" chosen"},none:"No selection",empty:"empty",choose:"Please choose",notListed:"not in the list",optionsFailed:"Options could not be loaded.",badValue:"Enter a valid value.",chooseValue:"Choose a value.",chooseRange:"Choose a range.",fullRange:"Use the full range",required:"required",locked:"cannot be changed here",search:"Search",nothingFound:"Nothing found",from:"from",to:"to",minimum:"minimum",maximum:"maximum",less:"less",more:"more",activeFilters:"Active filters",remove:function(r){return"Remove "+r},reset:"Reset",resetAll:"Reset all filters",view:"View",views:{fluent:{name:"Fluent",label:"Fluent, all pages below each other"},paged:{name:"Pages",label:"Pages, one at a time"}},previousPage:"Previous page",nextPage:"Next page",pageOf:function(r,e){return"Page "+r+" of "+e},notPrinted:function(r,e){return r+" of "+e+(r===1?" pages is missing here. It was":" pages are missing here. They were")+" not drawn yet. Print again in a moment."},loading:function(r){return"Loading "+(r||"the page")+"."},late:"This takes longer than usual.",cancel:"Cancel",missingTitle:"Required parameters missing",refusedTitle:function(r){return r===1?"This value cannot be used":"These values cannot be used"},refused:function(r,e){return r+': "'+e+'" is not allowed.'},fillIn:["Please fill in the required fields marked with","to view the report."],notFoundTitle:"Page not found",notFound:"There is no page at this address.",chooseInMenu:"Choose a page in the menu.",failedTitle:"This page could not be loaded",failed:"Something went wrong on the server.",tryLater:"Try again later.",errorID:function(r){return"Error ID: "+r+". Please add it when you report this problem."},loadFailedTitle:"The page could not be loaded",notChanged:"The page below has not changed.",tryAgain:"Try again, or reload this page.",noAnswer:"The server did not answer.",tooMany:"Too many requests.",tryIn:function(r){return"Try again in "+r+(r==="1"?" second.":" seconds.")},noReportPage:"The answer is no page of this report.",status:function(r){return"The server answered with HTTP "+r+"."}},Si={locale:"de-DE",number:function(r){return r.replace(".",",")},sidebar:"Men\xFC und Filter",fold:"Seitenleiste einklappen",unfold:"Seitenleiste \xF6ffnen",openSheet:"Men\xFC und Filter \xF6ffnen",close:"Schlie\xDFen",menu:"Seiten",filters:"Filter",openFilters:function(r){return"Filter \xF6ffnen"+(r?", "+r+" aktiv":"")},readAt:"Daten gelesen am",chosen:function(r){return r+" gew\xE4hlt"},none:"Keine Auswahl",empty:"leer",choose:"Bitte w\xE4hlen",notListed:"nicht in der Liste",optionsFailed:"Die Optionen konnten nicht geladen werden.",badValue:"Bitte einen g\xFCltigen Wert eingeben.",chooseValue:"Bitte einen Wert w\xE4hlen.",chooseRange:"Bitte einen Bereich w\xE4hlen.",fullRange:"Ganzen Bereich \xFCbernehmen",required:"Pflichtfeld",locked:"hier nicht \xE4nderbar",search:"Suchen",nothingFound:"Nichts gefunden",from:"ab",to:"bis",minimum:"Minimum",maximum:"Maximum",less:"weniger",more:"mehr",activeFilters:"Aktive Filter",remove:function(r){return r+" entfernen"},reset:"Zur\xFCcksetzen",resetAll:"Alle Filter zur\xFCcksetzen",view:"Ansicht",views:{fluent:{name:"Flie\xDFend",label:"Flie\xDFend, alle Seiten untereinander"},paged:{name:"Seiten",label:"Seiten, eine nach der anderen"}},previousPage:"Vorige Seite",nextPage:"N\xE4chste Seite",pageOf:function(r,e){return"Seite "+r+" von "+e},notPrinted:function(r,e){return r+" von "+e+(r===1?" Seiten fehlt hier. Sie war":" Seiten fehlen hier. Sie waren")+" noch nicht gezeichnet. Bitte gleich noch einmal drucken."},loading:function(r){return"L\xE4dt "+(r||"die Seite")+"."},late:"Das dauert l\xE4nger als sonst.",cancel:"Abbrechen",missingTitle:"Es fehlen Angaben",refusedTitle:function(r){return r===1?"Dieser Wert ist nicht m\xF6glich":"Diese Werte sind nicht m\xF6glich"},refused:function(r,e){return r+": \u201E"+e+"\u201C ist nicht erlaubt."},fillIn:["Bitte die Felder mit","ausf\xFCllen, um den Bericht zu sehen."],notFoundTitle:"Seite nicht gefunden",notFound:"Unter dieser Adresse gibt es keine Seite.",chooseInMenu:"Bitte eine Seite im Men\xFC w\xE4hlen.",failedTitle:"Diese Seite konnte nicht geladen werden",failed:"Auf dem Server ist ein Fehler aufgetreten.",tryLater:"Bitte sp\xE4ter noch einmal versuchen.",errorID:function(r){return"Fehler-ID: "+r+". Bitte bei einer Meldung mit angeben."},loadFailedTitle:"Die Seite konnte nicht geladen werden",notChanged:"Die Seite darunter ist unver\xE4ndert.",tryAgain:"Bitte noch einmal versuchen oder diese Seite neu laden.",noAnswer:"Der Server hat nicht geantwortet.",tooMany:"Zu viele Anfragen.",tryIn:function(r){return"Bitte in "+r+(r==="1"?" Sekunde":" Sekunden")+" noch einmal versuchen."},noReportPage:"Die Antwort ist keine Seite dieses Berichts.",status:function(r){return"Der Server hat mit HTTP "+r+" geantwortet."}};function Ze(r){return r==="de"?Si:Ai}var B=C`
  *, *::before, *::after {
    box-sizing: border-box;
  }
  [hidden] {
    display: none !important;
  }
  button, input {
    font: inherit;
    color: inherit;
  }
  button {
    padding: 0;
    border: 0;
    background: none;
    cursor: pointer;
    -webkit-tap-highlight-color: transparent;
  }
  button[aria-disabled="true"] {
    opacity: 0.4;
    cursor: default;
  }
  :focus-visible {
    outline: 2px solid var(--bino-shell-focus);
    outline-offset: 2px;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  .icon {
    display: block;
    flex: none;
    width: 18px;
    height: 18px;
    fill: none;
    stroke: currentColor;
    stroke-width: 1.7;
    stroke-linecap: round;
    stroke-linejoin: round;
  }
  .icon-button {
    display: grid;
    place-items: center;
    flex: none;
    width: 38px;
    height: 38px;
    border-radius: 9px;
  }
  .icon-button:hover {
    background: var(--bino-shell-soft);
  }
  .link {
    min-height: 28px;
    font-size: 13px;
    white-space: nowrap;
    text-decoration: underline;
    text-underline-offset: 3px;
  }
  .hidden-text {
    position: absolute;
    width: 1px;
    height: 1px;
    overflow: hidden;
    clip-path: inset(50%);
    white-space: nowrap;
  }
  .spinner {
    flex: none;
    width: 16px;
    height: 16px;
    border: 2px solid var(--bino-shell-line);
    border-top-color: var(--bino-shell-accent);
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }
  @keyframes spin {
    to { transform: rotate(1turn); }
  }
  @media (pointer: coarse) {
    .icon-button {
      width: 44px;
      height: 44px;
    }
    .link {
      min-height: 44px;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .spinner {
      animation: none;
    }
  }
`;var Je=class extends R{static properties={chips:{type:Array},texts:{type:Object}};static styles=[B,C`
    :host {
      display: flex;
      gap: 10px;
      align-items: center;
      min-width: 0;
    }
    ul {
      display: flex;
      gap: 6px;
      align-items: center;
      /* room for the focus ring */
      margin: -3px;
      padding: 3px;
      overflow-x: auto;
      scrollbar-width: none;
    }
    li {
      display: inline-flex;
      gap: 4px;
      align-items: center;
      flex: none;
      min-height: 30px;
      padding: 3px 11px;
      border-radius: 99px;
      background: var(--bino-shell-soft);
      font-size: 13px;
      white-space: nowrap;
    }
    li span {
      max-width: 220px;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    li:has(button) {
      padding-right: 3px;
    }
    li button {
      display: grid;
      place-items: center;
      width: 24px;
      height: 24px;
      border-radius: 50%;
    }
    li button:hover {
      background: var(--bino-shell-line);
    }
    li .icon {
      width: 13px;
      height: 13px;
    }
    .link {
      flex: none;
    }
    @media (pointer: coarse) {
      li {
        min-height: 36px;
      }
      li button {
        width: 32px;
        height: 32px;
      }
    }
  `];render(){return this.chips.length?p`
      <ul aria-label=${this.texts.activeFilters} @wheel=${this._onWheel}>
        ${this.chips.map(e=>p`
          <li><span title=${e.text}>${e.text}</span>${e.changes?p`
            <button type="button" aria-label=${this.texts.remove(e.name)} @click=${()=>this._onRemove(e)}>${O.close}</button>`:""}
          </li>`)}
      </ul>
      ${this.chips.some(e=>e.changes)?p`
        <button type="button" class="link" @click=${this._onReset}>${this.texts.reset}</button>`:""}
    `:""}willUpdate(){this._hadFocus=!!this.renderRoot.activeElement}updated(){this._hadFocus&&!this.renderRoot.activeElement&&[...this.renderRoot.querySelectorAll("li button")].at(-1)?.focus()}_onWheel(e){var t=e.currentTarget,i=t.scrollLeft;t.scrollLeft+=e.deltaY,t.scrollLeft!==i&&e.preventDefault()}_onRemove(e){this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e.changes,wait:0},bubbles:!0,composed:!0}))}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-chips",Je);var{I:$r}=Pt;var Vt=r=>r.strings===void 0;var Ei={},Wt=(r,e=Ei)=>r._$AH=e;var le=ne(class extends Y{constructor(r){if(super(r),r.type!==I.PROPERTY&&r.type!==I.ATTRIBUTE&&r.type!==I.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!Vt(r))throw Error("`live` bindings can only contain a single expression")}render(r){return r}update(r,[e]){if(e===q||e===S)return e;let t=r.element,i=r.name;if(r.type===I.PROPERTY){if(e===t[i])return q}else if(r.type===I.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(i))return q}else if(r.type===I.ATTRIBUTE&&t.getAttribute(i)===e+"")return q;return Wt(r),e}});var Kt=C`
  .picker {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 36px;
    padding: 5px 10px 5px 12px;
    border: 1px solid var(--bino-shell-line);
    border-radius: 9px;
    line-height: 1.3;
    text-align: left;
  }
  .picker:hover, .picker[aria-expanded="true"] {
    border-color: var(--bino-shell-accent);
  }
  .picker span {
    flex: 1;
    min-width: 0;
    overflow-wrap: anywhere;
    color: var(--bino-shell-muted);
  }
  .picker i {
    font-style: normal;
  }
  .picker b {
    font-weight: 600;
    color: var(--bino-shell-text);
  }
  .popup {
    position: fixed;
    z-index: 1;
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px;
    border: 1px solid var(--bino-shell-line);
    border-radius: 12px;
    background: var(--bino-shell-background);
    box-shadow: 0 12px 34px rgb(0 0 0 / 0.22);
    animation: grow 0.18s cubic-bezier(0.16, 1, 0.3, 1);
  }
  @keyframes grow {
    from { opacity: 0; transform: scale(0.9); }
  }
  .popup ul {
    flex: 1;
    min-height: 0;
    /* room for the focus ring */
    margin: 0 -4px;
    padding: 2px 4px;
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  .popup label, .popup li button {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    min-height: 32px;
    padding: 4px 8px;
    border-radius: 7px;
    line-height: 1.3;
    text-align: left;
    overflow-wrap: anywhere;
    cursor: pointer;
  }
  .popup label:hover, .popup li button:hover {
    background: var(--bino-shell-soft);
  }
  .popup label span, .popup li button span {
    flex: 1;
    min-width: 0;
  }
  .popup li button[aria-pressed="true"] {
    font-weight: 600;
  }
  .popup input[type="checkbox"] {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--bino-shell-accent);
  }
  .popup p {
    margin: 0;
    padding: 4px 8px;
    font-size: 13px;
    color: var(--bino-shell-muted);
  }
  @media (pointer: coarse) {
    .picker, .popup label, .popup li button {
      min-height: 44px;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .popup {
      animation: none;
    }
  }
`,et=class extends R{static properties={buttonId:{type:String},label:{type:String},required:{type:Boolean},text:{type:String},items:{type:Array},values:{type:Array},multiple:{type:Boolean},describedBy:{type:String},texts:{type:Object},_open:{state:!0},_search:{state:!0},_place:{state:!0}};constructor(){super(),this._open=!1,this._search="",this._place={},this._placePopup=this._placePopup.bind(this),this._onPointerdown=this._onPointerdown.bind(this)}createRenderRoot(){return this}disconnectedCallback(){super.disconnectedCallback(),this.close()}render(){return p`
      <button type="button" class="picker" id=${this.buttonId} aria-haspopup="dialog" aria-expanded=${this._open?"true":"false"}
        aria-describedby=${this.describedBy||S} @click=${this._onToggle} @keydown=${this._onKeydown}>
        <span>${this.label}${this.required?p`<i class="required" aria-hidden="true">*</i><i class="hidden-text"> (${this.texts.required})</i>`:""}: <b>${this.text}</b></span>${O.down}
      </button>
      ${this._open?this._renderPopup():""}
    `}_found(){var e=this._search.trim().toLocaleLowerCase();return this.items.filter(function(t){return t.label.toLocaleLowerCase().includes(e)})}_renderPopup(){var e=this._found();return p`
      <div class="popup" role="dialog" aria-label=${this.label} tabindex="-1" style=${se(this._place)}
        @keydown=${this._onKeydown} @focusout=${this._onFocusout}>
        <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
          .value=${le(this._search)} @input=${t=>{this._search=t.target.value}}>
        <ul>${e.map(t=>p`<li>${this._renderItem(t,this.values.includes(t.value))}</li>`)}</ul>
        ${e.length?"":p`<p role="status">${this.texts.nothingFound}</p>`}
      </div>`}_renderItem(e,t){return this.multiple?p`<label><input type="checkbox" value=${e.value} .checked=${le(t)} @change=${()=>this._pick(e)}><span>${e.label}</span></label>`:p`<button type="button" value=${e.value} aria-pressed=${t?"true":"false"} @click=${()=>this._pick(e)}>
      <span>${e.label}</span>${t?O.check:""}</button>`}_pick(e){this.dispatchEvent(new CustomEvent("pick",{detail:e.value})),this.multiple||this.close(!0)}async _onToggle(){if(this._open){this.close(!0);return}this._search="",this._placePopup(),this._open=!0,window.addEventListener("resize",this._placePopup),window.addEventListener("scroll",this._placePopup,!0),document.addEventListener("pointerdown",this._onPointerdown,!0),await this.updateComplete,this.querySelector(window.matchMedia("(pointer: coarse)").matches?".popup":".popup input")?.focus()}close(e){this._open&&(this._open=!1,window.removeEventListener("resize",this._placePopup),window.removeEventListener("scroll",this._placePopup,!0),document.removeEventListener("pointerdown",this._onPointerdown,!0),e&&this.querySelector(".picker").focus())}_placePopup(){var e=this.querySelector(".picker").getBoundingClientRect(),t=6,i=window.innerHeight-e.bottom-2*t,n=e.top-2*t,s=i>=Math.min(300,n),o=Math.max(e.width,240);this._place={width:o+"px",left:Math.max(t,Math.min(e.left,window.innerWidth-o-t))+"px",maxHeight:Math.min(s?i:n,360)+"px",top:s?e.bottom+t+"px":"auto",bottom:s?"auto":window.innerHeight-e.top+t+"px",transformOrigin:s?"50% 0":"50% 100%"}}_onPointerdown(e){e.composedPath().includes(this)||this.close()}_onFocusout(e){e.relatedTarget&&!this.contains(e.relatedTarget)&&this.close()}_onKeydown(e){if(this._open)if(e.key==="Escape")e.stopPropagation(),this.close(!0);else if(e.key==="ArrowDown"||e.key==="ArrowUp"){e.preventDefault();var t=Array.from(this.querySelectorAll(".popup input, .popup li button")),i=t.indexOf(e.target);t[Math.max(0,Math.min(i+(e.key==="ArrowDown"?1:-1),t.length-1))].focus()}else e.key==="Enter"&&e.target.type==="search"&&this._search.trim()&&this._found().length&&(e.preventDefault(),this._pick(this._found()[0]))}};customElements.define("bino-picker",et);var ki=6,Ti=20,Yt=document.createElement("canvas").getContext("2d"),tt=class extends R{static properties={param:{type:Object},state:{type:Object},epoch:{type:Number},texts:{type:Object},_halfTyped:{state:!0}};static styles=[B,Kt,C`
    :host {
      display: block;
    }
    .label {
      display: flex;
      gap: 8px;
      align-items: baseline;
      margin-bottom: 6px;
      font-size: 13px;
      font-weight: 600;
    }
    .label > :first-child {
      min-width: 0;
      overflow-wrap: anywhere;
    }
    .label .side {
      flex: none;
      margin-left: auto;
      font-weight: 400;
      color: var(--bino-shell-muted);
    }
    .note {
      margin: 6px 0 0;
      font-size: 13px;
      line-height: 1.4;
      color: var(--bino-shell-muted);
    }
    .label + .note {
      margin: -2px 0 6px;
    }
    .note.error, .required {
      color: var(--bino-shell-error);
    }
    .locked {
      display: flex;
      gap: 8px;
      margin: 0;
      font-size: 14px;
      color: var(--bino-shell-muted);
    }
    .locked span {
      min-width: 0;
      overflow-wrap: anywhere;
    }
    .pills {
      display: flex;
      flex-wrap: wrap;
      gap: 6px;
    }
    .pills button {
      max-width: 100%;
      min-height: 34px;
      padding: 0 12px;
      overflow-wrap: anywhere;
      border: 1px solid var(--bino-shell-line);
      border-radius: 99px;
      transition: background-color 0.12s, color 0.12s, transform 0.12s;
    }
    .pills button:hover {
      border-color: var(--bino-shell-muted);
    }
    .pills button:active {
      transform: scale(0.95);
    }
    .pills button[aria-pressed="true"] {
      border-color: var(--bino-shell-accent);
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .segments {
      position: relative;
      display: grid;
      grid-auto-flow: column;
      grid-auto-columns: 1fr;
      padding: 2px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 9px;
    }
    .segments button {
      position: relative;
      min-height: 32px;
      padding: 0 8px;
      border-radius: 7px;
      white-space: nowrap;
      transition: color 0.18s;
    }
    .segments button[aria-pressed="true"] {
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .segments .marker {
      position: absolute;
      top: 2px;
      bottom: 2px;
      left: calc(2px + (100% - 4px) * var(--at) / var(--count));
      width: calc((100% - 4px) / var(--count));
      border-radius: 7px;
      background: var(--bino-shell-accent);
      transition: left var(--bino-shell-glide);
    }
    .field {
      width: 100%;
      min-width: 0;
      min-height: 36px;
      padding: 0 10px;
      border: 1px solid var(--bino-shell-control);
      border-radius: 9px;
      background: var(--bino-shell-background);
    }
    .field[aria-invalid="true"] {
      border-color: var(--bino-shell-error);
    }
    .field::placeholder {
      color: var(--bino-shell-muted);
      opacity: 1;
    }
    .fields {
      display: flex;
      gap: 6px;
      align-items: center;
    }
    input[type="number"] {
      appearance: textfield;
    }
    input[type="number"]::-webkit-outer-spin-button,
    input[type="number"]::-webkit-inner-spin-button {
      appearance: none;
      margin: 0;
    }
    .fields .icon-button {
      width: 36px;
      height: 36px;
      border: 1px solid var(--bino-shell-control);
    }
    .sliders {
      position: relative;
      isolation: isolate;
      height: 28px;
    }
    .sliders::before, .sliders::after {
      content: '';
      position: absolute;
      top: 11px;
      height: 6px;
      border-radius: 3px;
      left: 0;
      right: 0;
      background: var(--bino-shell-line);
    }
    .sliders::after {
      left: var(--from);
      right: var(--rest);
      background: var(--bino-shell-accent);
    }
    .sliders input {
      position: absolute;
      z-index: 1;
      inset: 2px 0;
      width: 100%;
      height: 24px;
      margin: 0;
      appearance: none;
      background: transparent;
      pointer-events: none;
    }
    /* With both at the end only the first one can move. */
    .sliders input.above {
      z-index: 2;
    }
    .sliders input::-webkit-slider-thumb {
      appearance: none;
      width: 24px;
      height: 24px;
      border: 4px solid transparent;
      border-radius: 50%;
      background: var(--bino-shell-accent) padding-box;
      cursor: pointer;
      pointer-events: auto;
    }
    .sliders input::-moz-range-thumb {
      box-sizing: border-box;
      width: 24px;
      height: 24px;
      border: 4px solid transparent;
      border-radius: 50%;
      background: var(--bino-shell-accent) padding-box;
      cursor: pointer;
      pointer-events: auto;
    }
    .sliders input:focus-visible {
      outline: none;
    }
    .sliders input:focus-visible::-webkit-slider-thumb {
      outline: 2px solid var(--bino-shell-focus);
    }
    .sliders input:focus-visible::-moz-range-thumb {
      outline: 2px solid var(--bino-shell-focus);
    }
    @media (pointer: coarse) {
      .field {
        min-height: 44px;
        font-size: 16px; /* with a smaller one iOS zooms into the page */
      }
      .pills button, .segments button {
        min-height: 44px;
      }
      .fields .icon-button {
        width: 44px;
        height: 44px;
      }
    }
  `];constructor(){super(),this._typed=new Map,this._halfTyped=!1}willUpdate(e){e.has("epoch")&&(this._typed.clear(),this._halfTyped=!1,this.renderRoot.querySelectorAll("input").forEach(function(t){t.validity.badInput&&(t.value="")}),this.renderRoot.querySelector("bino-picker")?.close())}render(){var{param:e,state:t,texts:i}=this,n="param-"+e.name,s=this._typed.size>0,o=this._halfTyped?i.badValue:s?"":t.refused?t.refused.reason:t.missing?e.type==="select"?i.chooseValue:_e(e)?i.chooseRange:i.badValue:"",u=[e.description?n+"-desc":"",e.optionsFailed?n+"-options":"",o?n+"-error":""].filter(Boolean).join(" ")||S,h={id:n,label:ye(e),describedBy:u,invalid:!!o};return p`
      ${t.fixed?this._renderLocked(h):this._renderControl(h)}
      ${e.optionsFailed?p`<p class="note error" id="${n}-options">${i.optionsFailed}</p>`:""}
      ${o?p`<p class="note error" id="${n}-error">${o}</p>`:""}
    `}_renderLabel({id:e,label:t},i,n){var s=p`${t}${this.param.required&&!this.state.fixed?p`<span class="required" aria-hidden="true">*</span>`:""}${this.param.required&&!this.state.fixed&&this.param.type==="select"?p`<span class="hidden-text"> (${this.texts.required})</span>`:""}`;return p`
      <div class="label">
        ${n?p`<label for=${n}>${s}</label>`:p`<span id="${e}-label">${s}</span>`}
        ${i?p`<span class="side">${i}</span>`:""}
      </div>
      ${this._renderDescription(e)}`}_renderDescription(e){return this.param.description?p`<p class="note" id="${e}-desc">${this.param.description}</p>`:""}_renderLocked(e){var{param:t,state:i,texts:n}=this;return p`
      ${this._renderLabel(e)}
      <p class="locked" id=${e.id}>${O.lock}<span>${oe(t,i.values,i.max,n)} (${n.locked})</span></p>`}_renderControl(e){var{param:t,state:i}=this,n=t.options||{};switch(t.type){case"select":return this._renderSelect(e);case"number_range":return _e(t)?this._renderSliders(e):this._renderRange(e,n);case"number":return p`
          ${this._renderLabel(e,"",e.id)}
          <div class="fields">
            ${this._renderStep(e,-1,n.min)}
            ${this._renderField(e,"number",t.name,i.values[0],n)}
            ${this._renderStep(e,1,n.max)}
          </div>`;default:{var s=t.type==="date"?"date":t.type==="date_time"?"datetime-local":"text";return p`
          ${this._renderLabel(e,"",e.id)}
          ${this._renderField(e,s,t.name,i.values[0],n)}`}}}_renderField(e,t,i,n,s){return p`<input type=${t} class="field" id=${e.id} name=${i} aria-label=${e.name||S}
      .value=${le(this._typed.get(i)??(n||""))}
      placeholder=${this.param.default??""} min=${s.min??S} max=${s.max??S} step=${s.step??S}
      aria-required=${this.param.required&&i===this.param.name?"true":S} aria-invalid=${e.invalid?"true":"false"}
      aria-describedby=${e.describedBy} autocomplete="off"
      @input=${this._onType} @change=${o=>this._send(o.target,!1)} @blur=${o=>this._send(o.target,!0)} @keydown=${this._onKeydown}>`}_renderStep({label:e},t,i){var{param:n,state:s,texts:o}=this,u=parseFloat(this._typed.get(n.name)??s.values[0]);return p`<button type="button" class="icon-button" tabindex="-1" aria-label="${e}: ${t<0?o.less:o.more}"
      aria-disabled=${i!==void 0&&u*t>=i*t?"true":"false"} @click=${()=>this._onStep(t)}>
      ${t<0?O.less:O.more}</button>`}_renderRange(e,t){var{param:i,state:n,texts:s}=this,o=e.invalid&&!!n.refused&&n.refused.value!==n.values[0],u=e.invalid&&!(o&&n.refused.value===n.max),h=(b,m,v)=>({...e,id:b,name:e.label+" "+m,invalid:v});return p`
      ${this._renderLabel(e,"",e.id)}
      <div class="fields">
        ${this._renderField(h(e.id,s.minimum,u),"number",i.name,n.values[0],t)}
        <span>${s.to}</span>
        ${this._renderField(h(e.id+"-max",s.maximum,o),"number",i.name+"_max",n.max,t)}
      </div>`}_renderSliders(e){var{param:t,state:i,texts:n}=this,{min:s,max:o,step:u}=t.options,[h,b]=He(t,this._typed.get(t.name)??i.values[0],this._typed.get(t.name+"_max")??i.max),m=_=>o>s?(_-s)/(o-s)*100:0,v=(_,k,$,T,M)=>p`
      <input type="range" id=${_} name=${k} class=${M?"above":""} aria-label="${e.label} ${T}"
        min=${s} max=${o} step=${u??1} .value=${le(String($))}
        aria-describedby=${e.describedBy} @input=${this._onSlide} @change=${this._onSlid}>`;return p`
      ${this._renderLabel(e,n.number(String(h))+" "+n.to+" "+n.number(String(b)),e.id)}
      <div class="sliders" style="--from: ${m(h)}%; --rest: ${100-m(b)}%">
        ${v(e.id,t.name,h,n.minimum,m(h)>50)}
        ${v(e.id+"-max",t.name+"_max",b,n.maximum,!1)}
      </div>
      ${i.missing&&!this._typed.size?p`
        <button type="button" class="link" @click=${this._onFullRange}>${n.fullRange}</button>`:""}`}_renderSelect(e){var{param:t,state:i,texts:n}=this,s=Ne(t,i.values,n),o=!i.values.length,u=t.required&&!t.multiple?n.choose:oe(t,[],"",n),h=v=>o?v.value==="":i.values.includes(v.value);if(s.length<=ki&&s.every(v=>v.label.length<=Ti)){var b=!t.multiple&&s.length>1&&s.length*(this._widthOf(s)+16)<=232,m=s.findIndex(h);return p`
        ${this._renderLabel(e,o&&m<0?u:t.multiple?n.chosen(i.values.length):"")}
        <div id=${e.id} class=${b?"segments":"pills"} role="group" aria-labelledby="${e.id}-label" aria-describedby=${e.describedBy}
          style="--count: ${s.length}; --at: ${m}">
          ${b&&m>=0?p`<span class="marker"></span>`:""}
          ${s.map(v=>p`<button type="button" value=${v.value} aria-pressed=${h(v)?"true":"false"}
            @click=${()=>this._onPick(v.value,!0)}>${v.label}</button>`)}
        </div>`}return this._canBeNone()&&!t.multiple&&!s.some(v=>v.value==="")&&s.unshift({value:"",label:n.none}),p`
      ${this._renderDescription(e.id)}
      <bino-picker .buttonId=${e.id} .label=${e.label} .required=${!!t.required}
        .text=${o?u:t.multiple?String(i.values.length):oe(t,i.values,"",n)}
        .items=${s} .values=${o?[""]:i.values} .multiple=${!!t.multiple} .describedBy=${e.describedBy===S?"":e.describedBy}
        .texts=${n} @pick=${v=>this._onPick(v.detail)}></bino-picker>`}_widthOf(e){var{fontSize:t,fontFamily:i}=getComputedStyle(this);return Yt.font="600 "+t+" "+i,Math.max(...e.map(n=>Yt.measureText(n.label).width))}_canBeNone(){return!this.param.required&&!this.param.default}_onPick(e,t){var{param:i,state:n,texts:s}=this,o=n.values.filter(b=>b!==e),u=o.length<n.values.length,h;if(i.multiple)h=Ne(i,u?o:o.concat(e),s).map(b=>b.value).filter(b=>b===e?!u:o.includes(b));else{if(u&&!(t&&this._canBeNone()))return;h=u||!e?[]:[e]}!h.length&&i.allowEmpty&&(i.multiple||i.default)&&(h=[""]),this._change({[i.name]:h},i.multiple?400:0)}_onType(e){this._typed.set(e.target.name,e.target.value),this._halfTyped=!1,this.requestUpdate()}_onKeydown(e){e.key==="Enter"&&!e.isComposing&&this._send(e.target,!0)}_send(e,t){var{name:i,value:n,type:s,validity:o}=e;if(!(!this._typed.has(i)&&!o.badInput)){if(o.badInput){this._halfTyped=t;return}if(!(!t&&s.startsWith("date")&&n&&n<"1000")){this._typed.delete(i),this.requestUpdate(),n=n.trim();var u=(i===this.param.name?this.state.values[0]:this.state.max)||"";n!==u&&this._change({[i]:n?[n]:null},0)}}}_onStep(e){var t=this.renderRoot.getElementById("param-"+this.param.name);e<0?t.stepDown():t.stepUp(),this._typed.set(t.name,t.value),this._send(t,!0)}_onSlide(e){var[t,i]=this.renderRoot.querySelectorAll(".sliders input");parseFloat(t.value)>parseFloat(i.value)&&(e.target===t?t.value=i.value:i.value=t.value),this._typed.set(t.name,t.value),this._typed.set(i.name,i.value),this.requestUpdate()}_onFullRange(){this._onSlide({}),this.renderRoot.querySelector(".sliders input").focus(),this._onSlid()}_onSlid(){var e=Object.fromEntries(Array.from(this._typed,([t,i])=>[t,[i]]));this._typed.clear(),this._change(e,0)}_change(e,t){var{param:i,state:n}=this,s=be(z(i),"",e);this.state={...n,values:i.name in e?ie(i,s):n.values,max:i.name+"_max"in e?ae(i,s):n.max,refused:null},this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e,wait:t},bubbles:!0,composed:!0}))}};customElements.define("bino-filter",tt);var it=class extends R{static properties={params:{type:Array},query:{type:String},pageQuery:{type:String},invalid:{type:Array},fixed:{type:Object},canReset:{type:Boolean},epoch:{type:Number},texts:{type:Object}};static styles=[B,C`
    :host {
      display: block;
    }
    bino-filter + bino-filter {
      margin-top: 16px;
    }
    .link {
      margin-top: 10px;
    }
  `];render(){return p`
      <div role="group" aria-label=${this.texts.filters}>
        ${this.params.map(e=>p`
          <bino-filter .param=${e} .state=${this._stateOf(e)} .epoch=${this.epoch} .texts=${this.texts}></bino-filter>`)}
      </div>
      ${this.canReset?p`<button type="button" class="link" @click=${this._onReset}>${this.texts.resetAll}</button>`:""}
    `}_stateOf(e){var t=this.fixed[e.name];if(t)return{fixed:!0,values:t.filter(Boolean),max:this.fixed[e.name+"_max"]?.[0]||""};var i=K(this.query,z(e))===K(this.pageQuery,z(e));return{values:ie(e,this.query),max:ae(e,this.query),missing:Ue(e,this.query),refused:i&&this.invalid.find(n=>n.name===e.name)}}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-filters",it);var xe=class extends Y{constructor(e){if(super(e),this.it=S,e.type!==I.CHILD)throw Error(this.constructor.directiveName+"() can only be used in child bindings")}render(e){if(e===S||e==null)return this._t=void 0,this.it=e;if(e===q)return e;if(typeof e!="string")throw Error(this.constructor.directiveName+"() called with a non-string value");if(e===this.it)return this._t;this.it=e;let t=[e];return t.raw=t,this._t={_$litType$:this.constructor.resultType,strings:t,values:[]}}};xe.directiveName="unsafeHTML",xe.resultType=1;var Qt=ne(xe);var rt=class extends R{static properties={markup:{type:String}};static styles=[B,C`
    :host {
      display: block;
      font-size: 14px;
      line-height: 1.5;
      overflow-wrap: anywhere;
    }
    p, h1, h2, h3, h4, h5, h6 {
      margin: 0;
      font-size: inherit;
    }
    a {
      padding: 4px 0; /* a larger target, the lines stay where they are */
      color: inherit;
      text-underline-offset: 3px;
    }
    img {
      max-width: 100%;
      vertical-align: middle;
    }
    small {
      display: block;
      font-size: 13px;
      font-weight: 400;
      line-height: 1.4;
      color: var(--bino-shell-muted);
    }
    /* A logo with the name next to it, and a small line below the name. */
    :host([place="header"]) {
      font-size: 17px;
      font-weight: 700;
      line-height: 1.2;
    }
    :host([place="header"]) img {
      height: 34px;
    }
    .logo {
      display: flex;
      flex-wrap: wrap;
      gap: 6px 10px;
      align-items: center;
    }
    .logo > span {
      flex: 1 1 90px;
      min-width: 0;
    }
  `];render(){return Qt(this.markup||"")}updated(){this.getAttribute("place")==="header"&&this.renderRoot.querySelectorAll("p").forEach(function(e){if(!(e.childNodes.length<2||!e.firstChild.matches?.("img, a:has(> img)"))){var t=document.createElement("span");t.append(...[...e.childNodes].slice(1)),e.append(t),e.classList.add("logo")}}),this.renderRoot.querySelectorAll("a[href]").forEach(function(e){var t=document.createElement("a");t.href=e.getAttribute("href"),!(!t.protocol.startsWith("http")||t.origin===window.location.origin)&&(e.setAttribute("target","_blank"),e.setAttribute("rel",((e.getAttribute("rel")||"")+" noopener").trim()))})}};customElements.define("bino-markup",rt);function Mi(r){var e=r.split(/[^\p{L}\p{N}]+/u).filter(Boolean);return e.length>1?e[0][0]+e[1][0]:(e[0]||r).slice(0,2)}function Pi(r){var e=[];return r.forEach(function(t){var i=e.at(-1);i&&i.title===t.group?i.entries.push(t):e.push({title:t.group,entries:[t]})}),e}var nt=class extends R{static properties={entries:{type:Array},current:{type:Object},loading:{type:Boolean},query:{type:String},folded:{type:Boolean,reflect:!0},texts:{type:Object},_tip:{state:!0}};static styles=[B,C`
    :host {
      display: block;
    }
    nav {
      position: relative;
    }
    h2 {
      margin: 0 0 6px;
      font-size: 13px;
      font-weight: 600;
      color: var(--bino-shell-muted);
    }
    .group + .group {
      margin-top: 14px;
    }
    a {
      position: relative;
      display: flex;
      gap: 10px;
      align-items: center;
      min-height: 40px;
      margin: 0 -10px;
      padding: 4px 10px;
      border-radius: 8px;
      color: inherit;
      font-weight: 500;
      line-height: 1.3;
      text-decoration: none;
      overflow-wrap: anywhere;
      -webkit-tap-highlight-color: transparent;
    }
    a:hover {
      background: color-mix(in srgb, var(--bino-shell-soft) 55%, transparent);
    }
    a[aria-current] {
      font-weight: 650;
    }
    .title {
      flex: 1;
    }
    .initials {
      display: none;
    }
    #marker {
      position: absolute;
      border-radius: 8px;
      background: var(--bino-shell-soft);
    }
    #marker.placed {
      transition: left var(--bino-shell-glide), top var(--bino-shell-glide),
        width var(--bino-shell-glide), height var(--bino-shell-glide);
    }
    :host([folded]) h2 {
      display: none;
    }
    :host([folded]) .group + .group {
      margin-top: 8px;
      border-top: 1px solid var(--bino-shell-line);
      padding-top: 8px;
    }
    :host([folded]) a {
      justify-content: center;
      width: 40px;
      margin: 0 auto;
      padding: 0;
    }
    :host([folded]) .initials {
      display: block;
    }
    :host([folded]) a[aria-busy="true"] .initials {
      display: none;
    }
    #tip {
      position: fixed;
      z-index: 1;
      transform: translateY(-50%);
      max-width: 260px;
      padding: 5px 10px;
      border-radius: 8px;
      background: var(--bino-shell-text);
      color: var(--bino-shell-background);
      font-size: 13px;
      overflow-wrap: anywhere;
      pointer-events: none;
    }
    @media (pointer: coarse) {
      a {
        min-height: 44px;
      }
    }
  `];constructor(){super(),this.entries=[],this._tip=null,this._resize=new ResizeObserver(this._placeMarker.bind(this))}render(){return p`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${Pi(this.entries).map(e=>p`
          <div class="group">
            ${e.title?p`<h2>${e.title}</h2>`:""}
            <ul>${e.entries.map(t=>this._renderEntry(t))}</ul>
          </div>`)}
      </nav>
      ${this.folded&&this._tip?p`<span id="tip" aria-hidden="true" style=${se(this._tip.place)}>${this._tip.title}</span>`:""}
    `}_renderEntry(e){var t=e===this.current,i=t&&this.loading,n=K(this.query,e.params||[]),s=u=>this._showTip(u.currentTarget,e.title),o=()=>{this._tip=null};return p`
      <li>
        <a href=${e.path+(n?"?"+n:"")} aria-current=${t?"page":S} aria-busy=${i?"true":S}
          @pointerenter=${s} @pointerleave=${o} @focus=${s} @blur=${o}>
          <span class="initials" aria-hidden="true">${Mi(e.title)}</span>
          <span class="title ${this.folded?"hidden-text":""}">${e.title}</span>
          ${i?p`<span class="spinner"></span>`:""}
        </a>
      </li>`}firstUpdated(){this._resize.observe(this.renderRoot.querySelector("nav"))}updated(){this._placeMarker()}_placeMarker(){var e=this.renderRoot.getElementById("marker"),t=this.renderRoot.querySelector("a[aria-current]");e.hidden=!t||!t.offsetHeight,!e.hidden&&(e.style.left=t.offsetLeft+"px",e.style.top=t.offsetTop+"px",e.style.width=t.offsetWidth+"px",e.style.height=t.offsetHeight+"px",e.offsetTop,e.classList.add("placed"))}_showTip(e,t){var i=e.getBoundingClientRect();this._tip={title:t,place:{left:i.right+16+"px",top:i.top+i.height/2+"px"}}}_onKeydown(e){e.key==="Escape"&&(this._tip=null)}};customElements.define("bino-menu",nt);var st=class extends R{static properties={at:{type:Number},count:{type:Number},locked:{type:Boolean},texts:{type:Object}};static styles=[B,C`
    :host {
      display: flex;
      gap: 2px;
      align-items: center;
      white-space: nowrap;
    }
    p {
      min-width: 104px;
      margin: 0;
      padding: 0 6px;
      font-weight: 600;
      font-variant-numeric: tabular-nums;
      text-align: center;
    }
  `];render(){return p`
      ${this._renderButton(-1,O.previous,this.texts.previousPage,this.at>0)}
      <p role="status" aria-live="polite">${this.texts.pageOf(this.at+1,this.count)}</p>
      ${this._renderButton(1,O.next,this.texts.nextPage,this.at<this.count-1)}
    `}_renderButton(e,t,i,n){return p`<button type="button" class="icon-button" title=${i} aria-label=${i}
      aria-disabled=${n&&!this.locked?"false":"true"} @click=${()=>this._onClick(e)}>${t}</button>`}_onClick(e){this.dispatchEvent(new CustomEvent("bino-turn",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-pager",st);var ot=class extends R{static properties={text:{type:String},late:{type:Boolean},texts:{type:Object}};static styles=[B,C`
    :host {
      display: flex;
      gap: 12px;
      align-items: center;
      font-size: 14px;
      color: #ffffff;
    }
    :host([shown]) {
      padding: 10px 16px;
      border-radius: 12px;
      background: #11161a;
      box-shadow: 0 10px 30px rgb(0 0 0 / 0.35);
      animation: rise 0.18s cubic-bezier(0.16, 1, 0.3, 1);
    }
    @keyframes rise {
      from { opacity: 0; transform: translateY(6px); }
    }
    p {
      margin: 0;
      overflow-wrap: anywhere;
    }
    .spinner {
      border-color: #4a555b;
      border-top-color: #5cdae5;
    }
    button {
      min-height: 30px;
      color: #5cdae5;
      font-weight: 650;
      white-space: nowrap;
    }
    :focus-visible {
      outline-color: #5cdae5;
    }
    @media (prefers-reduced-motion: reduce) {
      :host([shown]) {
        animation: none;
      }
    }
  `];render(){return p`
      ${this.text?p`<span class="spinner"></span>`:""}
      <p role="status" aria-live="polite">${this.text}${this.late?" "+this.texts.late:""}</p>
      ${this.late?p`<button type="button" @click=${this._onCancel}>${this.texts.cancel}</button>`:""}
    `}_onCancel(){this.dispatchEvent(new CustomEvent("bino-cancel",{bubbles:!0,composed:!0}))}};customElements.define("bino-status",ot);var Xt=["fluent","paged"],at=class extends R{static properties={view:{type:String},small:{type:Boolean},texts:{type:Object}};static styles=[B,C`
    div {
      position: relative;
      display: grid;
      grid-auto-flow: column;
      grid-auto-columns: minmax(0, 1fr);
      padding: 2px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 9px;
      font-size: 13px;
    }
    button {
      position: relative;
      display: flex;
      flex-wrap: wrap; /* without room the name goes below the icon, out of view */
      gap: 0 6px;
      justify-content: center;
      height: 32px;
      padding: 0 10px;
      overflow: hidden;
      line-height: 32px;
      border-radius: 7px;
      white-space: nowrap;
      transition: color 0.18s;
    }
    button .icon {
      height: inherit;
    }
    .tight span {
      flex-basis: 100%;
    }
    button[aria-pressed="true"] {
      color: var(--bino-shell-on-accent);
      font-weight: 600;
    }
    .marker {
      position: absolute;
      top: 2px;
      bottom: 2px;
      left: calc(2px + (100% - 4px) * var(--at) / 2);
      width: calc((100% - 4px) / 2);
      border-radius: 7px;
      background: var(--bino-shell-accent);
      transition: left var(--bino-shell-glide), scale var(--bino-shell-glide);
    }
    div:active .marker {
      scale: 0.94 0.84;
    }
    @media (pointer: coarse) {
      button {
        min-width: 44px;
        height: 44px;
        line-height: 44px;
      }
    }
  `];render(){return p`
      <div role="group" aria-label=${this.texts.view} style="--at: ${Xt.indexOf(this.view)}">
        <span class="marker"></span>
        ${Xt.map(e=>p`<button type="button" value=${e} title=${this.texts.views[e].label} aria-label=${this.texts.views[e].label}
          aria-pressed=${e===this.view?"true":"false"} @click=${()=>this._onClick(e)}>${O[e]}${this.small?"":p`<span>${this.texts.views[e].name}</span>`}</button>`)}
      </div>
    `}firstUpdated(){new ResizeObserver(()=>this._hideNames()).observe(this)}_hideNames(){var e=this.renderRoot.querySelector("div");e.classList.remove("tight");var t=Array.from(e.querySelectorAll("button span"));e.classList.toggle("tight",t.some(i=>i.offsetTop>=i.parentElement.clientHeight))}updated(e){this._hideNames(),!(!e.get("view")||window.matchMedia("(prefers-reduced-motion: reduce)").matches)&&this.renderRoot.querySelector(".marker").animate([{scale:"1 1"},{scale:"1.14 0.78",offset:.4},{scale:"1 1"}],{duration:280,easing:"ease-out"})}_onClick(e){e!==this.view&&this.dispatchEvent(new CustomEvent("bino-view",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-view-switch",at);var L=window.__binoServeConfig||{},dt=L.menu||[],D=L.queryParams||[],Fe=L.missingParams||[],he=L.invalidParams||[],we=L.fixedParams||{},N=L.currentPath||"/",ni=L.currentURL||"/",$e=L.readAt,Ie=L.initialContextBase64||"",x=Ze(document.documentElement.lang),Gt="bino-serve-folded",Zt="bino-serve-view:"+L.id,Jt=!!L.shell?.viewSwitch,Ri={ArrowLeft:-1,ArrowUp:-1,PageUp:-1,Home:-1/0,ArrowRight:1,ArrowDown:1,PageDown:1,End:1/0},Ci='#side, input, textarea, select, [contenteditable], [role="menu"], [role="listbox"], [role="slider"]';function Q(){return window.location.pathname+window.location.search}function Se(r){return new URL(r,window.location.origin).pathname}function de(r){return dt.find(function(e){return Se(e.path)===Se(r)})}function lt(r,e){return e?r+"?"+e:r}function Li(){for(var r=document.activeElement;r?.shadowRoot?.activeElement;)r=r.shadowRoot.activeElement;return r}function Oi(r){var e=document.createElement("p");return e.textContent=r,e.outerHTML}function ei(r){try{return window.localStorage.getItem(r)}catch{return null}}function ti(r,e){try{window.localStorage.setItem(r,e)}catch{}}function ii(r){return new DOMParser().parseFromString(Ct(r),"text/html").querySelector("bn-context")}function ri(r){return r.composedPath().some(function(e){return e.matches?.(Ci)})}function ht(r){return new Promise(function(e){setTimeout(e,r)})}function Ae(r,e,t){return Object.assign(new Error(r),{help:e,id:t})}async function si(r,e){try{var t=await fetch(r,{headers:{"X-Requested-With":"bino-serve"},signal:e});return{response:t,text:await t.text()}}catch{throw Ae(x.noAnswer)}}async function Bi(r,e){await Promise.all(Array.from(r.querySelectorAll("bn-dataset[src], bn-datasource[src]"),async function(t){var i=await si(t.getAttribute("src"),e);i.response.ok&&(t.textContent=i.text,t.removeAttribute("src"))}))}var ut=class extends R{static properties={narrow:{type:Boolean,reflect:!0},folded:{type:Boolean,reflect:!0},sheetOpen:{type:Boolean,reflect:!0,attribute:"sheet-open"},chromeless:{type:Boolean,reflect:!0},_path:{state:!0},_query:{state:!0},_epoch:{state:!0},_loading:{state:!0},_busy:{state:!0},_covered:{state:!0},_loadingText:{state:!0},_late:{state:!0}};static styles=[B,C`
    :host {
      display: grid;
      grid: 'side bar' auto 'side content' minmax(0, 1fr) / 272px minmax(0, 1fr);
      width: 100%;
      height: 100%;
      background: var(--bino-shell-canvas);
      transition: grid-template-columns var(--bino-shell-glide);
    }
    :host([folded]) {
      grid-template-columns: 64px minmax(0, 1fr);
    }
    :host([narrow]) {
      grid: 'bar' auto 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([chromeless]) {
      grid: 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([chromeless]) :is(#side, #bar) {
      display: none;
    }
    #side, #bar, #pager, bino-status {
      font: 15px/1.45 var(--bino-font-sans);
    }
    #side, #bar, #pager {
      color: var(--bino-shell-text);
      color-scheme: var(--bino-shell-scheme);
      background: var(--bino-shell-background);
    }
    #side {
      grid-area: side;
      position: relative;
      z-index: 2;
      display: flex;
      flex-direction: column;
      overflow: hidden auto;
      border-right: 1px solid var(--bino-shell-line);
      padding-left: env(safe-area-inset-left, 0px);
    }
    #head {
      display: flex;
      gap: 8px;
      align-items: center;
      flex: none;
      padding: calc(14px + env(safe-area-inset-top, 0px)) 8px 14px 16px;
    }
    #head bino-markup {
      flex: 1;
      min-width: 0;
    }
    #middle {
      position: relative; /* a hidden text in a filter scrolls with it */
      flex: 1;
      min-height: 160px;
      overflow: hidden auto;
      overscroll-behavior: contain;
      scrollbar-width: thin;
    }
    #middle > * {
      padding: 14px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #read-at {
      margin: 0;
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #footer {
      flex: none;
      padding: 14px 16px calc(14px + env(safe-area-inset-bottom, 0px));
      border-top: 1px solid var(--bino-shell-line);
    }
    :host([folded]) #head, :host([folded]) #middle > * {
      padding-left: 12px;
      padding-right: 12px;
    }
    :host([folded]) #fold {
      width: 40px;
    }
    #open-filters {
      position: relative;
    }
    #open-filters button {
      position: relative;
      width: 40px;
    }
    #open-filters .count {
      position: absolute;
      top: 1px;
      right: 0;
      min-width: 16px;
      padding: 0 4px;
      border-radius: 99px;
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-size: 11px;
      line-height: 16px;
      text-align: center;
    }
    #bar {
      grid-area: bar;
      z-index: 1;
      display: flex;
      gap: 6px 10px;
      align-items: center;
      min-height: 52px;
      padding: calc(8px + env(safe-area-inset-top, 0px)) 16px 8px;
      border-bottom: 1px solid var(--bino-shell-line);
    }
    h1 {
      flex: none;
      max-width: 50%;
      margin: 0;
      overflow: hidden;
      font-size: 17px;
      line-height: 1.3;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    :host(:not([narrow])) h1:has(~ #view) {
      max-width: 40%;
    }
    h1:focus-visible {
      outline-offset: -2px;
    }
    #content {
      grid-area: content;
      min-width: 0;
      position: relative;
      isolation: isolate;
    }
    #outlet {
      position: relative;
      height: 100%;
      overflow: auto;
      -webkit-overflow-scrolling: touch;
      overscroll-behavior: contain;
    }
    @media screen {
      #outlet.paged { /* a message and the report share the height */
        display: flex;
        flex-direction: column;
      }
    }
    #frame {
      position: absolute;
      inset: 0;
      overflow: hidden;
      background: var(--bino-shell-canvas);
    }
    #frame:not(.shown) {
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-transition-fast);
    }
    #frame > div {
      position: absolute;
      background: var(--bino-surface);
      box-shadow: 0 10px 28px rgb(17 22 26 / 0.16);
    }
    #progress {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      height: 3px;
      overflow: hidden;
    }
    #progress::before {
      content: '';
      display: block;
      width: 38%;
      height: 100%;
      border-radius: 3px;
      background: var(--bino-shell-accent);
      animation: progress 1s ease-in-out infinite;
    }
    @keyframes progress {
      from { transform: translateX(-100%); }
      to { transform: translateX(270%); }
    }
    @media (prefers-reduced-motion: reduce) {
      #progress::before {
        width: 100%;
        animation: none;
      }
    }
    #pager {
      position: absolute;
      bottom: calc(14px + env(safe-area-inset-bottom, 0px));
      left: 50%;
      z-index: 10;
      padding: 4px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 14px;
      box-shadow: 0 8px 26px rgb(0 0 0 / 0.2);
      transform: translateX(-50%);
    }
    #view {
      flex: 0 1000 auto; /* its texts go before a chip does */
      min-width: 84px;
      margin-left: auto;
    }
    bino-status {
      grid-area: content;
      place-self: start center;
      z-index: 12;
      margin-top: 16px;
      max-width: min(520px, 92%);
    }
    #scrim {
      position: fixed;
      inset: 0;
      z-index: 10;
      background: rgb(10 13 15 / 0.5);
      opacity: 0;
      pointer-events: none;
      transition: opacity var(--bino-shell-glide);
    }
    :host([narrow][sheet-open]) #scrim {
      opacity: 1;
      pointer-events: auto;
    }
    :host([narrow]) #side {
      position: fixed;
      inset: 0 auto 0 0;
      z-index: 11;
      width: min(300px, 86%);
      visibility: hidden;
      transform: translateX(-102%);
      transition: transform var(--bino-shell-glide), visibility var(--bino-shell-glide);
    }
    :host([narrow][sheet-open]) #side {
      visibility: visible;
      transform: none;
      transition-property: transform; /* else it cannot take the focus yet */
    }
    /* The sheet covers the place above. */
    :host([narrow][sheet-open]) bino-status {
      place-self: end center;
      margin-bottom: calc(16px + env(safe-area-inset-bottom, 0px));
    }
    :host([narrow]) #bar {
      flex-wrap: wrap;
      padding-left: calc(8px + env(safe-area-inset-left, 0px));
      padding-right: 12px;
    }
    :host([narrow]) h1 {
      flex: 1;
      max-width: none;
    }
    :host([narrow]) bino-chips:not([hidden]) {
      flex: 0 0 100%;
      padding-left: 4px;
    }
    @media print {
      #side,
      #bar,
      #frame,
      #progress,
      #pager,
      #scrim,
      bino-status {
        display: none !important;
      }
    }
  `];constructor(){super(),this._mq=window.matchMedia("(min-width: 1024px)"),this._syncMode(),this.chromeless=!1,this._path=N,this._query=window.location.search,this._epoch=0,this._loading=!1,this._busy=!1,this._covered=!1,this._emptyPage={},this._loadingText="",this._late=!1,this._timers=[],this._load=null,this._next=null,this._view=Jt&&/^(fluent|paged)$/.exec(ei(Zt))?.[0]||L.shell?.view,this._pages=null,this._nextPages=null}render(){var e=de(this._path),t=zt(D,this._query,we,x),i=t.some(function(h){return h.changes}),n=new Set(t.map(function(h){return h.param})).size,s=this.narrow&&this.sheetOpen,o=this._pages?.count||0,u=Jt&&o>1?p`
      <bino-view-switch id="view" .view=${this._view} .small=${this.narrow} .texts=${x}></bino-view-switch>`:"";return p`
      <aside id="side" aria-label=${x.sidebar} role=${this.narrow?"dialog":S} aria-modal=${this.narrow?"true":S}
        ?inert=${this.narrow&&!this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${L.shell?.header||Oi(L.shell?.title||"")}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded?"false":"true"} title=${this.folded?x.unfold:x.fold}
            aria-label=${this.folded?x.unfold:x.fold} @click=${()=>this._setFolded(!this.folded)}>${O.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${x.close} @click=${this._closeSheet}>${O.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${dt} .current=${e} .loading=${this._loading&&e!==de(N)} .query=${this._query}
            .folded=${this.folded} .texts=${x}></bino-menu>
          <bino-filters ?hidden=${this.folded||!D.length} .params=${D} .query=${this._query}
            .pageQuery=${new URL(this._shownURL||ni,window.location.origin).search} .invalid=${he} .fixed=${we}
            .canReset=${i} .epoch=${this._epoch} .texts=${x}></bino-filters>
          <div id="open-filters" ?hidden=${!this.folded||!D.length}>
            <button type="button" class="icon-button" title=${x.openFilters(0)} aria-label=${x.openFilters(n)}
              @click=${this._openFilters}>${O.filter}${n?p`<span class="count">${n}</span>`:""}</button>
          </div>
          <p id="read-at" ?hidden=${this.folded||!$e}>${$e?p`${x.readAt} <time datetime=${$e}>${new Date($e).toLocaleString(x.locale,{dateStyle:"medium",timeStyle:"short"})}</time>`:""}</p>
        </div>
        <bino-markup id="footer" ?hidden=${this.folded||!L.shell?.footer} .markup=${L.shell?.footer}></bino-markup>
      </aside>
      <header id="bar" ?inert=${s}>
        <button id="open-sheet" type="button" class="icon-button" ?hidden=${!this.narrow} aria-haspopup="dialog" aria-controls="side"
          aria-expanded=${this.sheetOpen?"true":"false"} aria-label=${x.openSheet} @click=${this._openSheet}>${O.menu}</button>
        <h1 tabindex="-1">${e?e.title:x.notFoundTitle}</h1>
        ${this.narrow?u:""}
        <bino-chips ?hidden=${!t.length} .chips=${t} .texts=${x}></bino-chips>
        ${this.narrow?"":u}
      </header>
      <main id="content" ?inert=${s}>
        <div id="outlet" aria-busy=${this._loading?"true":"false"} ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered?"shown":""} aria-hidden="true"><div style=${se(this._emptyPage)}></div></div>
        ${this._busy?p`<div id="progress" aria-hidden="true"></div>`:""}
        ${this._pages?.paged?p`
          <bino-pager id="pager" .at=${this._pages.at} .count=${o} .locked=${this._covered} .texts=${x}></bino-pager>`:""}
      </main>
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${x}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `}firstUpdated(){this._outlet=this.renderRoot.getElementById("outlet"),this._fit=Ot(this._outlet),this._notPrinted=document.createElement("div"),this._notPrinted.className="bino-not-printed",this.prepend(this._notPrinted),this._pageIsShown(),this._mq.addEventListener("change",this._syncMode.bind(this)),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-change",this._onChange.bind(this)),this.addEventListener("bino-reset",this._onReset.bind(this)),this.addEventListener("bino-cancel",this._cancelLoad.bind(this)),this.addEventListener("bino-turn",e=>this._turn(e.detail)),this.addEventListener("bino-view",e=>this._setView(e.detail)),this._outlet.addEventListener("touchstart",this._onTouchStart.bind(this),{passive:!0}),this._outlet.addEventListener("touchend",this._onTouchEnd.bind(this),{passive:!0}),this._initContent()}_pageIsShown(){this._shownURL=Q(),this._shownEntry=history.state,this._path=N,this._query=window.location.search,this._loading=!1,this.chromeless=!dt.length&&!D.length,this.requestUpdate()}_syncMode(){this.narrow=!this._mq.matches,this.sheetOpen=!1,this.folded=!this.narrow&&!!ei(Gt)}_setFolded(e){this.folded=e,ti(Gt,e?"1":"")}async _openFilters(){this._setFolded(!1),await this.updateComplete,this.renderRoot.getElementById("fold").focus()}async _openSheet(){this.sheetOpen=!0,await this.updateComplete,this.renderRoot.getElementById("close").focus()}async _closeSheet(){this.sheetOpen&&(this.sheetOpen=!1,await this.updateComplete,this.renderRoot.getElementById("open-sheet").focus())}_onKeydown(e){e.key==="Escape"&&this._closeSheet();var t=Ri[e.key];!t||!this._pages?.paged||this.sheetOpen||e.defaultPrevented||e.ctrlKey||e.metaKey||e.altKey||e.shiftKey||ri(e)||(e.preventDefault(),this._turn(t,e.repeat))}_onTouchStart(e){var t=e.touches.length===1&&!(window.visualViewport?.scale>1.05)&&!ri(e);this._touch=t?{x:e.touches[0].clientX,y:e.touches[0].clientY}:null}_onTouchEnd(e){if(this._touch){var t=e.changedTouches[0].clientX-this._touch.x,i=e.changedTouches[0].clientY-this._touch.y;this._touch=null,Math.abs(t)>=50&&Math.abs(t)>2*Math.abs(i)&&this._turn(t<0?1:-1)}}_turn(e,t){var i=this._pages;if(!(!i?.paged||this._covered)){var n=Math.max(0,Math.min(i.count-1,i.at+e));if(n!==i.at&&(i.show(n),this.requestUpdate(),!this._load?.isBack)){var s=Q()+ve(n);t?history.replaceState(history.state,"",s):(history.pushState(history.state+1,"",s),this._shownEntry=history.state)}}}_setView(e){this._view=e,ti(Zt,e),this._nextPages?.setPaged(e==="paged");var t=this._pages;e==="paged"&&(t.at=t.mostIn(this._outlet.getBoundingClientRect())),t.setPaged(e==="paged"),this._showPages(t),t.paged||this._scrollToPage(t.at),this._syncAddress(),t.drawRest()}_showPages(e){this._pages=e,this._outlet.classList.toggle("paged",!!e?.paged),this._fit.rebind(),this._updateNotPrinted(),this.requestUpdate()}_updateNotPrinted(){var e=this._pages?.waiting;this._notPrinted.textContent=e?x.notPrinted(e,this._pages.count):""}_syncAddress(){var e=this._pages;if(!(!e||this._view!=="paged"||this._load?.isBack)){var t=window.location.hash;(/^#page=/.test(t)?t!==ve(e.at):e.pageOf(t)!==e.at)&&history.replaceState(history.state,"",Q()+ve(e.at))}}_scrollToPage(e){var t=this._pages.element(e);if(t){var i=parseFloat(getComputedStyle(this._pages.report).paddingTop);this._outlet.scrollTop+=t.getBoundingClientRect().top-this._outlet.getBoundingClientRect().top-i}}_initContent(){if(this._started=Lt(),L.error){this._showPageError(L.error);return}if(Fe&&Fe.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}this._started=this._started.then(this._injectInitialContent.bind(this))}_injectInitialContent(){if(Ie){var e=ii(Ie);Ie=null;var t=window.location.hash,i=this._takePages(e);i.at=i.pageOf(t),i.setPaged(this._view==="paged"),this._shownReport().replaceWith(e),this._showPages(i),this._load||this._syncAddress(),i.paged?i.drawRest():t&&te(e).then(()=>{i===this._pages&&!i.paged&&!this._outlet.scrollTop&&this._scrollToPage(i.at)})}}_takePages(e){return new qe(e,this._updateNotPrinted.bind(this))}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),Be(p`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){this.querySelectorAll("bn-context").forEach(function(e){e.remove()}),this._removeBanners(),this._pages?.stop(),this._showPages(null)}_showMissingParamsMessage(){this._clearPage(),this._addBanner(p`
      <strong>${he.length?x.refusedTitle(he.length):x.missingTitle}</strong>
      ${he.map(function(e){var t=D.find(function(i){return i.name===e.name});return p`<p>${x.refused(ye(t),e.value)} ${e.reason}</p>`})}
      ${Fe.length>he.length?p`<p>${x.fillIn[0]} <span class="required">*</span> ${x.fillIn[1]}</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(p`
      ${e.status===404?p`<strong>${x.notFoundTitle}</strong><p>${x.notFound} ${x.chooseInMenu}</p>`:p`<strong>${x.failedTitle}</strong><p>${x.failed} ${x.tryLater}</p>`}
      <p>${x.errorID(e.id)}</p>`)}_onChange(e){this._apply(e.detail.changes,e.detail.wait)}_onReset(){this._epoch++,this._apply(jt(D,we),0)}async _apply(e,t){var i=be(D.flatMap(z),this._query,e),n=lt(N,i),s=document.activeElement!==document.body;if(this._path!==N){this._query=i;var o=new URL(this._load.url,window.location.origin),u=de(this._path)?.params||[];i=be(u,o.search,e),i!==K(o.search,u)&&this._loadContent(lt(o.pathname,i),!0,t)}else D.some(function(h){return!we[h.name]&&Ue(h,i)})?(this._stopLoad(),this._endFeedback(),this._loading=!1,this._path=N,this._query=i):n===this._shownURL&&!L.error?(this._load&&this._cancelLoad(),this._query=i):n!==this._load?.url&&this._loadContent(n,!0,t);await this.updateComplete,await this.renderRoot.querySelector("bino-chips").updateComplete,s&&document.activeElement===document.body&&this._focusStart()}_follow(e,t,i){if(this._closeSheet(),e!==de(N)){var n=new URLSearchParams(t),s=D.map(z).filter(function(h){return n.has(h[0])||n.has(h[1])}).flat(),o=(e.params||[]).filter(function(h){return!n.has(h)&&!s.includes(h)});t=[K(this._query,o),n.toString()].filter(Boolean).join("&")}var u=lt(e.path,t.replace(/^\?/,""));i&&u===this._shownURL&&!this._load&&!L.error?window.location.hash=i:this._navigateTo(u,i)}_navigateTo(e,t){this._loadContent(e,!0,void 0,t)}async _loadContent(e,t,i,n=""){this._load||(this._focused=Li()),this._stopLoad();var s=new AbortController;this._load={stop:s,url:e,isBack:!t};var o=Se(e)===Se(N);this._showTarget(e,o),this._startFeedback(e,o);var u=this,h=function(){return n||(o&&u._pages?.paged?ve(u._pages.at):"")},b=function(v){return v.pageOf(t?h():window.location.hash)};try{if(i&&await ht(i),s.signal.aborted)return;if(L.error){this._loadWhole(e,t,n);return}var m=await this._fetchPage(e,s.signal,!0);if(s.signal.aborted)return;if(m.config.version!==L.version){this._loadWhole(e,t,h());return}if(m.report&&(await Bi(m.report,s.signal),await this._drawHidden(m.report,b,s.signal),s.signal.aborted))return}catch(v){if(s.signal.aborted)return;console.error("bino: navigation failed",v),this._cancelLoad(),this._showLoadError(v);return}Fe=m.config.missingParams||[],he=m.config.invalidParams||[],we=m.config.fixedParams||{},D=m.config.queryParams||[],N=m.config.currentPath||N,$e=m.config.readAt,document.documentElement.lang=m.language,x=Ze(m.language),m.report?(this._shownReport()||this._closeSheet(),n=t?h():window.location.hash,this._swap(o&&t),!this._pages.paged&&n&&this._scrollToPage(this._pages.at)):(n="",this._showMissingParamsMessage()),t&&e!==Q()&&history.pushState(history.state+1,"",e+n),document.title=m.title,this._load=null,this._syncAddress(),this._endFeedback(),this._pageIsShown(),(i===void 0||!o)&&this._epoch++,this._restoreFocus()}_loadWhole(e,t,i){var n=this;this._load.stop.signal.addEventListener("abort",function(){window.stop()}),window.addEventListener("pagehide",function(){n._load=null,n._giveUp()},{once:!0}),t&&e!==Q()?window.location.assign(e+i):window.location.reload()}async _fetchPage(e,t,i){var{response:n,text:s}=await si(e,t),o=n.headers.get("Retry-After");if(i&&n.status===503&&o&&o<=30)return await ht(o*1e3),this._fetchPage(e,t,!1);if(n.status===429)throw Ae(x.tooMany,o>0?x.tryIn(o):x.tryLater);var u=new DOMParser().parseFromString(s,"text/html"),h=u.getElementById("bino-serve-config")?.textContent||"",b=h.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);if(!b)throw Ae(n.ok?x.noReportPage:x.status(n.status));var m=JSON.parse(b[1]);if(m.error)throw m.error.status===404?Ae(x.notFound,x.chooseInMenu,m.error.id):Ae(x.failed,x.tryLater,m.error.id);return{config:m,title:u.title,language:u.documentElement.lang,report:ii(m.initialContextBase64)}}_shownReport(){return this.querySelector("bn-context:not(.bino-next, .bino-old)")}async _drawHidden(e,t,i){if(await Promise.race([this._started,ht(2e3)]),!i.aborted){Ie="";var n=this._shownReport();this._oldSeparator=n&&n.getAttribute("group-separator"),this._mustCover=!!n&&this._oldSeparator!==e.getAttribute("group-separator"),this._mustCover&&(this._covered=this._measurePage(),n.removeAttribute("group-separator")),this._pages?.stop();var s=this._nextPages=this._takePages(e);for(s.at=t(s),s.setPaged(this._view==="paged"),e.classList.add("bino-next"),e.inert=!0,this._next=e,this._paper=document.createElement("style"),this._paper.textContent=Array.from(document.querySelectorAll("style[data-bn-page-size]"),function(o){return o.textContent}).pop()||"",e.append(this._paper),this._notPrinted.after(e),this._fit.rebind(),await te(e,i);s.paged&&s.at!==t(s)&&!i.aborted;)s.show(t(s)),await te(e,i)}}_swap(e){var t=this._next,i=this._shownReport(),n=this._outlet,s=e?n.scrollTop:0,o=i&&i.getBoundingClientRect().top,u=this._pages?.paged&&i?.offsetHeight;if(this._next=null,this._paper.remove(),this._removeBanners(),t.classList.remove("bino-next"),t.inert=!1,i&&this._covered)i.remove();else if(i){i.classList.add("bino-old"),i.inert=!0;var h=this._fit;setTimeout(function(){i.remove(),h.rebind()},200)}if(this._showPages(this._nextPages),this._nextPages=null,this._pages.drawRest(),n.scrollTop=s,i){var b=o-n.getBoundingClientRect().top+n.scrollTop;i.style.top=b+"px",i.style.height=(u||Math.max(0,Math.max(t.offsetHeight,n.clientHeight)-b))+"px"}}_showTarget(e,t){this._path=t?N:Se(e),t&&(this._query=new URL(e,window.location.origin).search),this._loading=!0}_startFeedback(e,t){var i=this,n=de(e)?.title;this._timers.forEach(clearTimeout),this._loadingText="",this._late=!1,this._mustCover=!1,this._timers=[setTimeout(function(){i._busy=!0,i._covered=(!t||i._mustCover)&&i._measurePage();var s=i._shownReport();s&&s.classList.toggle("bino-pale",!i._covered)},100),setTimeout(function(){i._loadingText=x.loading(n)},600),setTimeout(function(){i._late=!0},3e3)]}_endFeedback(){this._timers.forEach(clearTimeout),this._busy=!1,this._covered=!1,this._loadingText="",this._late=!1;var e=this._shownReport();e&&e.classList.remove("bino-pale")}_measurePage(){var e=this._pages?.paged?".bino-current":"bn-layout-page",t=Array.from(this.querySelectorAll("bn-context:not(.bino-next, .bino-old) > "+e),function(s){return s.getBoundingClientRect()}),i=this._outlet.getBoundingClientRect(),n=t.find(function(s){return s.bottom>i.top});return n?(this._emptyPage={top:t[0].top-i.top+this._outlet.scrollTop+"px",left:n.left-i.left+"px",width:n.width+"px",height:n.height+"px"},!0):!1}_stopLoad(){if(this._load&&(this._load.stop.abort(),this._load=null,this._next)){this._next.remove(),this._next=null,this._nextPages.stop(),this._nextPages=null,this._pages?.drawRest();var e=this._shownReport();if(e){this._oldSeparator&&e.setAttribute("group-separator",this._oldSeparator);var t=document.createComment("");e.append(t),t.remove()}this._fit.rebind()}}async _giveUp(){if(this._stopLoad(),this._endFeedback(),this._path=N,this._query=new URL(this._shownURL,window.location.origin).search,this._loading=!1,this._mustCover){if(this._covered=this._measurePage(),await te(this._shownReport()),this._load)return;this._covered=!1}this._restoreFocus()}async _restoreFocus(){await this.updateComplete;var e=window.parent===window||document.hasFocus();!e||document.activeElement!==document.body||(this._focused.focus({preventScroll:!0}),this._focused!==document.body&&document.activeElement===document.body&&this._focusStart())}_focusStart(){this.renderRoot.querySelector(this.sheetOpen?"#close":"h1").focus({preventScroll:!0})}_cancelLoad(){if(this._giveUp(),this._shownURL!==Q()){var e=this._shownEntry-history.state;e?history.go(e):history.replaceState(history.state,"",this._shownURL)}}_onPopState(){if(this._shownURL!==Q()){this._loadContent(Q(),!1);return}history.state===null&&history.replaceState(this._shownEntry+1,"");var e=history.state!==this._shownEntry;this._shownEntry=history.state,this._load?.isBack&&this._giveUp(),e&&this._showPlace(window.location.hash),this._syncAddress()}_showPlace(e){var t=this._pages;t&&(t.paged?(t.show(t.pageOf(e)),this.requestUpdate()):/^#page=/.test(e)&&this._scrollToPage(t.pageOf(e)))}_showLoadError(e){this._loadError&&this._loadError.remove(),this._loadError=this._addBanner(p`
      <strong>${x.loadFailedTitle}</strong>
      <p>${e.message} ${e.help||x.tryAgain}</p>
      ${e.id?p`<p>${x.errorID(e.id)}</p>`:""}
      <p>${x.notChanged}</p>`)}};customElements.define("bino-serve-shell",ut);document.addEventListener("click",function(r){if(!(r.defaultPrevented||r.button||r.metaKey||r.ctrlKey||r.shiftKey||r.altKey)){var e=r.composedPath().find(function(o){return o.matches?.("a[href]")});if(!(!e||(e.getAttribute("target")||"_self")!=="_self")){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var i=new URL(t,window.location.origin),n=de(i.pathname),s=document.querySelector("bino-serve-shell");n&&s&&(r.preventDefault(),s._follow(n,i.search,i.hash))}}}});window.addEventListener("popstate",function(){var r=document.querySelector("bino-serve-shell");r&&r._onPopState()});L.error||history.replaceState(history.state||0,"",ni+window.location.hash);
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
lit-html/directives/unsafe-html.js:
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

lit-html/directives/style-map.js:
  (**
   * @license
   * Copyright 2018 Google LLC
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
