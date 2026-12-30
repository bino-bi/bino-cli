var ye=globalThis,xe=ye.ShadowRoot&&(ye.ShadyCSS===void 0||ye.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,Ue=Symbol(),lt=new WeakMap,se=class{constructor(e,t,i){if(this._$cssResult$=!0,i!==Ue)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(xe&&e===void 0){let i=t!==void 0&&t.length===1;i&&(e=lt.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),i&&lt.set(t,e))}return e}toString(){return this.cssText}},dt=r=>new se(typeof r=="string"?r:r+"",void 0,Ue),R=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((i,n,s)=>i+(o=>{if(o._$cssResult$===!0)return o.cssText;if(typeof o=="number")return o;throw Error("Value passed to 'css' function must be a 'css' function result: "+o+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+r[s+1],r[0]);return new se(t,r,Ue)},ht=(r,e)=>{if(xe)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let i=document.createElement("style"),n=ye.litNonce;n!==void 0&&i.setAttribute("nonce",n),i.textContent=t.cssText,r.appendChild(i)}},qe=xe?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let i of e.cssRules)t+=i.cssText;return dt(t)})(r):r;var{is:zt,defineProperty:jt,getOwnPropertyDescriptor:Vt,getOwnPropertyNames:Wt,getOwnPropertySymbols:Kt,getPrototypeOf:Qt}=Object,$e=globalThis,ut=$e.trustedTypes,Yt=ut?ut.emptyScript:"",Xt=$e.reactiveElementPolyfillSupport,oe=(r,e)=>r,Ie={toAttribute(r,e){switch(e){case Boolean:r=r?Yt:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},ct=(r,e)=>!zt(r,e),pt={attribute:!0,type:String,converter:Ie,reflect:!1,useDefault:!1,hasChanged:ct};Symbol.metadata??=Symbol("metadata"),$e.litPropertyMetadata??=new WeakMap;var z=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=pt){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let i=Symbol(),n=this.getPropertyDescriptor(e,i,t);n!==void 0&&jt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,i){let{get:n,set:s}=Vt(this.prototype,e)??{get(){return this[t]},set(o){this[t]=o}};return{get:n,set(o){let f=n?.call(this);s?.call(this,o),this.requestUpdate(e,f,i)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??pt}static _$Ei(){if(this.hasOwnProperty(oe("elementProperties")))return;let e=Qt(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(oe("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(oe("properties"))){let t=this.properties,i=[...Wt(t),...Kt(t)];for(let n of i)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[i,n]of t)this.elementProperties.set(i,n)}this._$Eh=new Map;for(let[t,i]of this.elementProperties){let n=this._$Eu(t,i);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let i=new Set(e.flat(1/0).reverse());for(let n of i)t.unshift(qe(n))}else e!==void 0&&t.push(qe(e));return t}static _$Eu(e,t){let i=t.attribute;return i===!1?void 0:typeof i=="string"?i:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let i of t.keys())this.hasOwnProperty(i)&&(e.set(i,this[i]),delete this[i]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return ht(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,i){this._$AK(e,i)}_$ET(e,t){let i=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,i);if(n!==void 0&&i.reflect===!0){let s=(i.converter?.toAttribute!==void 0?i.converter:Ie).toAttribute(t,i.type);this._$Em=e,s==null?this.removeAttribute(n):this.setAttribute(n,s),this._$Em=null}}_$AK(e,t){let i=this.constructor,n=i._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let s=i.getPropertyOptions(n),o=typeof s.converter=="function"?{fromAttribute:s.converter}:s.converter?.fromAttribute!==void 0?s.converter:Ie;this._$Em=n;let f=o.fromAttribute(t,s.type);this[n]=f??this._$Ej?.get(n)??f,this._$Em=null}}requestUpdate(e,t,i,n=!1,s){if(e!==void 0){let o=this.constructor;if(n===!1&&(s=this[e]),i??=o.getPropertyOptions(e),!((i.hasChanged??ct)(s,t)||i.useDefault&&i.reflect&&s===this._$Ej?.get(e)&&!this.hasAttribute(o._$Eu(e,i))))return;this.C(e,t,i)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:i,reflect:n,wrapped:s},o){i&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,o??t??this[e]),s!==!0||o!==void 0)||(this._$AL.has(e)||(this.hasUpdated||i||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,s]of this._$Ep)this[n]=s;this._$Ep=void 0}let i=this.constructor.elementProperties;if(i.size>0)for(let[n,s]of i){let{wrapped:o}=s,f=this[n];o!==!0||this._$AL.has(n)||f===void 0||this.C(n,void 0,s,f)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(i=>i.hostUpdate?.()),this.update(t)):this._$EM()}catch(i){throw e=!1,this._$EM(),i}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};z.elementStyles=[],z.shadowRootOptions={mode:"open"},z[oe("elementProperties")]=new Map,z[oe("finalized")]=new Map,Xt?.({ReactiveElement:z}),($e.reactiveElementVersions??=[]).push("2.1.2");var Ne=globalThis,ft=r=>r,we=Ne.trustedTypes,mt=we?we.createPolicy("lit-html",{createHTML:r=>r}):void 0,De="$lit$",j=`lit$${Math.random().toFixed(9).slice(2)}$`,ze="?"+j,Zt=`<${ze}>`,X=document,le=()=>X.createComment(""),de=r=>r===null||typeof r!="object"&&typeof r!="function",je=Array.isArray,xt=r=>je(r)||typeof r?.[Symbol.iterator]=="function",Fe=`[ 	
\f\r]`,ae=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,gt=/-->/g,bt=/>/g,Q=RegExp(`>|${Fe}(?:([^\\s"'>=/]+)(${Fe}*=${Fe}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),vt=/'/g,_t=/"/g,$t=/^(?:script|style|textarea|title)$/i,Ve=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),m=Ve(1),q=Ve(2),yi=Ve(3),O=Symbol.for("lit-noChange"),S=Symbol.for("lit-nothing"),yt=new WeakMap,Y=X.createTreeWalker(X,129);function wt(r,e){if(!je(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return mt!==void 0?mt.createHTML(e):e}var At=(r,e)=>{let t=r.length-1,i=[],n,s=e===2?"<svg>":e===3?"<math>":"",o=ae;for(let f=0;f<t;f++){let h=r[f],y,w,b=-1,u=0;for(;u<h.length&&(o.lastIndex=u,w=o.exec(h),w!==null);)u=o.lastIndex,o===ae?w[1]==="!--"?o=gt:w[1]!==void 0?o=bt:w[2]!==void 0?($t.test(w[2])&&(n=RegExp("</"+w[2],"g")),o=Q):w[3]!==void 0&&(o=Q):o===Q?w[0]===">"?(o=n??ae,b=-1):w[1]===void 0?b=-2:(b=o.lastIndex-w[2].length,y=w[1],o=w[3]===void 0?Q:w[3]==='"'?_t:vt):o===_t||o===vt?o=Q:o===gt||o===bt?o=ae:(o=Q,n=void 0);let A=o===Q&&r[f+1].startsWith("/>")?" ":"";s+=o===ae?h+Zt:b>=0?(i.push(y),h.slice(0,b)+De+h.slice(b)+j+A):h+j+(b===-2?f:A)}return[wt(r,s+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),i]},he=class r{constructor({strings:e,_$litType$:t},i){let n;this.parts=[];let s=0,o=0,f=e.length-1,h=this.parts,[y,w]=At(e,t);if(this.el=r.createElement(y,i),Y.currentNode=this.el.content,t===2||t===3){let b=this.el.content.firstChild;b.replaceWith(...b.childNodes)}for(;(n=Y.nextNode())!==null&&h.length<f;){if(n.nodeType===1){if(n.hasAttributes())for(let b of n.getAttributeNames())if(b.endsWith(De)){let u=w[o++],A=n.getAttribute(b).split(j),$=/([.?@])?(.*)/.exec(u);h.push({type:1,index:s,name:$[2],strings:A,ctor:$[1]==="."?Se:$[1]==="?"?Ee:$[1]==="@"?ke:G}),n.removeAttribute(b)}else b.startsWith(j)&&(h.push({type:6,index:s}),n.removeAttribute(b));if($t.test(n.tagName)){let b=n.textContent.split(j),u=b.length-1;if(u>0){n.textContent=we?we.emptyScript:"";for(let A=0;A<u;A++)n.append(b[A],le()),Y.nextNode(),h.push({type:2,index:++s});n.append(b[u],le())}}}else if(n.nodeType===8)if(n.data===ze)h.push({type:2,index:s});else{let b=-1;for(;(b=n.data.indexOf(j,b+1))!==-1;)h.push({type:7,index:s}),b+=j.length-1}s++}}static createElement(e,t){let i=X.createElement("template");return i.innerHTML=e,i}};function Z(r,e,t=r,i){if(e===O)return e;let n=i!==void 0?t._$Co?.[i]:t._$Cl,s=de(e)?void 0:e._$litDirective$;return n?.constructor!==s&&(n?._$AO?.(!1),s===void 0?n=void 0:(n=new s(r),n._$AT(r,t,i)),i!==void 0?(t._$Co??=[])[i]=n:t._$Cl=n),n!==void 0&&(e=Z(r,n._$AS(r,e.values),n,i)),e}var Ae=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:i}=this._$AD,n=(e?.creationScope??X).importNode(t,!0);Y.currentNode=n;let s=Y.nextNode(),o=0,f=0,h=i[0];for(;h!==void 0;){if(o===h.index){let y;h.type===2?y=new J(s,s.nextSibling,this,e):h.type===1?y=new h.ctor(s,h.name,h.strings,this,e):h.type===6&&(y=new Te(s,this,e)),this._$AV.push(y),h=i[++f]}o!==h?.index&&(s=Y.nextNode(),o++)}return Y.currentNode=X,n}p(e){let t=0;for(let i of this._$AV)i!==void 0&&(i.strings!==void 0?(i._$AI(e,i,t),t+=i.strings.length-2):i._$AI(e[t])),t++}},J=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,i,n){this.type=2,this._$AH=S,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=i,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=Z(this,e,t),de(e)?e===S||e==null||e===""?(this._$AH!==S&&this._$AR(),this._$AH=S):e!==this._$AH&&e!==O&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):xt(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==S&&de(this._$AH)?this._$AA.nextSibling.data=e:this.T(X.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:i}=e,n=typeof i=="number"?this._$AC(e):(i.el===void 0&&(i.el=he.createElement(wt(i.h,i.h[0]),this.options)),i);if(this._$AH?._$AD===n)this._$AH.p(t);else{let s=new Ae(n,this),o=s.u(this.options);s.p(t),this.T(o),this._$AH=s}}_$AC(e){let t=yt.get(e.strings);return t===void 0&&yt.set(e.strings,t=new he(e)),t}k(e){je(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,i,n=0;for(let s of e)n===t.length?t.push(i=new r(this.O(le()),this.O(le()),this,this.options)):i=t[n],i._$AI(s),n++;n<t.length&&(this._$AR(i&&i._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let i=ft(e).nextSibling;ft(e).remove(),e=i}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},G=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,i,n,s){this.type=1,this._$AH=S,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=s,i.length>2||i[0]!==""||i[1]!==""?(this._$AH=Array(i.length-1).fill(new String),this.strings=i):this._$AH=S}_$AI(e,t=this,i,n){let s=this.strings,o=!1;if(s===void 0)e=Z(this,e,t,0),o=!de(e)||e!==this._$AH&&e!==O,o&&(this._$AH=e);else{let f=e,h,y;for(e=s[0],h=0;h<s.length-1;h++)y=Z(this,f[i+h],t,h),y===O&&(y=this._$AH[h]),o||=!de(y)||y!==this._$AH[h],y===S?e=S:e!==S&&(e+=(y??"")+s[h+1]),this._$AH[h]=y}o&&!n&&this.j(e)}j(e){e===S?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Se=class extends G{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===S?void 0:e}},Ee=class extends G{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==S)}},ke=class extends G{constructor(e,t,i,n,s){super(e,t,i,n,s),this.type=5}_$AI(e,t=this){if((e=Z(this,e,t,0)??S)===O)return;let i=this._$AH,n=e===S&&i!==S||e.capture!==i.capture||e.once!==i.once||e.passive!==i.passive,s=e!==S&&(i===S||n);n&&this.element.removeEventListener(this.name,this,i),s&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Te=class{constructor(e,t,i){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=i}get _$AU(){return this._$AM._$AU}_$AI(e){Z(this,e)}},St={M:De,P:j,A:ze,C:1,L:At,R:Ae,D:xt,V:Z,I:J,H:G,N:Ee,U:ke,B:Se,F:Te},Gt=Ne.litHtmlPolyfillSupport;Gt?.(he,J),(Ne.litHtmlVersions??=[]).push("3.3.2");var Me=(r,e,t)=>{let i=t?.renderBefore??e,n=i._$litPart$;if(n===void 0){let s=t?.renderBefore??null;i._$litPart$=n=new J(e.insertBefore(le(),s),s,void 0,t??{})}return n._$AI(r),n};var We=globalThis,L=class extends z{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Me(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return O}};L._$litElement$=!0,L.finalized=!0,We.litElementHydrateSupport?.({LitElement:L});var Jt=We.litElementPolyfillSupport;Jt?.({LitElement:L});(We.litElementVersions??=[]).push("4.2.2");var I={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},ee=r=>(...e)=>({_$litDirective$:r,values:e}),K=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,i){this._$Ct=e,this._$AM=t,this._$Ci=i}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var Et="important",ei=" !"+Et,te=ee(class extends K{constructor(r){if(super(r),r.type!==I.ATTRIBUTE||r.name!=="style"||r.strings?.length>2)throw Error("The `styleMap` directive must be used in the `style` attribute and must be the only part in the attribute.")}render(r){return Object.keys(r).reduce((e,t)=>{let i=r[t];return i==null?e:e+`${t=t.includes("-")?t:t.replace(/(?:^(webkit|moz|ms|o)|)(?=[A-Z])/g,"-$&").toLowerCase()}:${i};`},"")}update(r,[e]){let{style:t}=r.element;if(this.ft===void 0)return this.ft=new Set(Object.keys(e)),this.render(e);for(let i of this.ft)e[i]==null&&(this.ft.delete(i),i.includes("-")?t.removeProperty(i):t[i]=null);for(let i in e){let n=e[i];if(n!=null){this.ft.add(i);let s=typeof n=="string"&&n.endsWith(ei);i.includes("-")||s?t.setProperty(i,s?n.slice(0,-11):n,s?Et:""):t[i]=n}}return O}});var kt=(function(){"use strict";let r=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:r,afterNodeAdded:r,beforeNodeMorphed:r,afterNodeMorphed:r,beforeNodeRemoved:r,afterNodeRemoved:r,beforeAttributeUpdated:r},head:{style:"merge",shouldPreserve:u=>u.getAttribute("im-preserve")==="true",shouldReAppend:u=>u.getAttribute("im-re-append")==="true",shouldRemove:r,afterHeadMorphed:r},restoreFocus:!0};function t(u,A,$={}){u=w(u);let T=b(A),M=y(u,T,$),E=n(M,()=>f(M,u,T,d=>d.morphStyle==="innerHTML"?(s(d,u,T),Array.from(u.childNodes)):i(d,u,T)));return M.pantry.remove(),E}function i(u,A,$){let T=b(A);return s(u,T,$,A,A.nextSibling),Array.from(T.childNodes)}function n(u,A){if(!u.config.restoreFocus)return A();let $=document.activeElement;if(!($ instanceof HTMLInputElement||$ instanceof HTMLTextAreaElement))return A();let{id:T,selectionStart:M,selectionEnd:E}=$,d=A();return T&&T!==document.activeElement?.getAttribute("id")&&($=u.target.querySelector(`[id="${T}"]`),$?.focus()),$&&!$.selectionEnd&&E&&$.setSelectionRange(M,E),d}let s=(function(){function u(a,l,c,p=null,v=null){l instanceof HTMLTemplateElement&&c instanceof HTMLTemplateElement&&(l=l.content,c=c.content),p||=l.firstChild;for(let _ of c.childNodes){if(p&&p!=v){let C=$(a,_,p,v);if(C){C!==p&&M(a,p,C),o(C,_,a),p=C.nextSibling;continue}}if(_ instanceof Element){let C=_.getAttribute("id");if(a.persistentIds.has(C)){let D=E(l,C,p,a);o(D,_,a),p=D.nextSibling;continue}}let k=A(l,_,p,a);k&&(p=k.nextSibling)}for(;p&&p!=v;){let _=p;p=p.nextSibling,T(a,_)}}function A(a,l,c,p){if(p.callbacks.beforeNodeAdded(l)===!1)return null;if(p.idMap.has(l)){let v=document.createElement(l.tagName);return a.insertBefore(v,c),o(v,l,p),p.callbacks.afterNodeAdded(v),v}else{let v=document.importNode(l,!0);return a.insertBefore(v,c),p.callbacks.afterNodeAdded(v),v}}let $=(function(){function a(p,v,_,k){let C=null,D=v.nextSibling,at=0,U=_;for(;U&&U!=k;){if(c(U,v)){if(l(p,U,v))return U;C===null&&(p.idMap.has(U)||(C=U))}if(C===null&&D&&c(U,D)&&(at++,D=D.nextSibling,at>=2&&(C=void 0)),p.activeElementAndParents.includes(U))break;U=U.nextSibling}return C||null}function l(p,v,_){let k=p.idMap.get(v),C=p.idMap.get(_);if(!C||!k)return!1;for(let D of k)if(C.has(D))return!0;return!1}function c(p,v){let _=p,k=v;return _.nodeType===k.nodeType&&_.tagName===k.tagName&&(!_.getAttribute?.("id")||_.getAttribute?.("id")===k.getAttribute?.("id"))}return a})();function T(a,l){if(a.idMap.has(l))g(a.pantry,l,null);else{if(a.callbacks.beforeNodeRemoved(l)===!1)return;l.parentNode?.removeChild(l),a.callbacks.afterNodeRemoved(l)}}function M(a,l,c){let p=l;for(;p&&p!==c;){let v=p;p=p.nextSibling,T(a,v)}return p}function E(a,l,c,p){let v=p.target.getAttribute?.("id")===l&&p.target||p.target.querySelector(`[id="${l}"]`)||p.pantry.querySelector(`[id="${l}"]`);return d(v,p),g(a,v,c),v}function d(a,l){let c=a.getAttribute("id");for(;a=a.parentNode;){let p=l.idMap.get(a);p&&(p.delete(c),p.size||l.idMap.delete(a))}}function g(a,l,c){if(a.moveBefore)try{a.moveBefore(l,c)}catch{a.insertBefore(l,c)}else a.insertBefore(l,c)}return u})(),o=(function(){function u(d,g,a){return a.ignoreActive&&d===document.activeElement?null:(a.callbacks.beforeNodeMorphed(d,g)===!1||(d instanceof HTMLHeadElement&&a.head.ignore||(d instanceof HTMLHeadElement&&a.head.style!=="morph"?h(d,g,a):(A(d,g,a),E(d,a)||s(a,d,g))),a.callbacks.afterNodeMorphed(d,g)),d)}function A(d,g,a){let l=g.nodeType;if(l===1){let c=d,p=g,v=c.attributes,_=p.attributes;for(let k of _)M(k.name,c,"update",a)||c.getAttribute(k.name)!==k.value&&c.setAttribute(k.name,k.value);for(let k=v.length-1;0<=k;k--){let C=v[k];if(C&&!p.hasAttribute(C.name)){if(M(C.name,c,"remove",a))continue;c.removeAttribute(C.name)}}E(c,a)||$(c,p,a)}(l===8||l===3)&&d.nodeValue!==g.nodeValue&&(d.nodeValue=g.nodeValue)}function $(d,g,a){if(d instanceof HTMLInputElement&&g instanceof HTMLInputElement&&g.type!=="file"){let l=g.value,c=d.value;T(d,g,"checked",a),T(d,g,"disabled",a),g.hasAttribute("value")?c!==l&&(M("value",d,"update",a)||(d.setAttribute("value",l),d.value=l)):M("value",d,"remove",a)||(d.value="",d.removeAttribute("value"))}else if(d instanceof HTMLOptionElement&&g instanceof HTMLOptionElement)T(d,g,"selected",a);else if(d instanceof HTMLTextAreaElement&&g instanceof HTMLTextAreaElement){let l=g.value,c=d.value;if(M("value",d,"update",a))return;l!==c&&(d.value=l),d.firstChild&&d.firstChild.nodeValue!==l&&(d.firstChild.nodeValue=l)}}function T(d,g,a,l){let c=g[a],p=d[a];if(c!==p){let v=M(a,d,"update",l);v||(d[a]=g[a]),c?v||d.setAttribute(a,""):M(a,d,"remove",l)||d.removeAttribute(a)}}function M(d,g,a,l){return d==="value"&&l.ignoreActiveValue&&g===document.activeElement?!0:l.callbacks.beforeAttributeUpdated(d,g,a)===!1}function E(d,g){return!!g.ignoreActiveValue&&d===document.activeElement&&d!==document.body}return u})();function f(u,A,$,T){if(u.head.block){let M=A.querySelector("head"),E=$.querySelector("head");if(M&&E){let d=h(M,E,u);return Promise.all(d).then(()=>{let g=Object.assign(u,{head:{block:!1,ignore:!0}});return T(g)})}}return T(u)}function h(u,A,$){let T=[],M=[],E=[],d=[],g=new Map;for(let l of A.children)g.set(l.outerHTML,l);for(let l of u.children){let c=g.has(l.outerHTML),p=$.head.shouldReAppend(l),v=$.head.shouldPreserve(l);c||v?p?M.push(l):(g.delete(l.outerHTML),E.push(l)):$.head.style==="append"?p&&(M.push(l),d.push(l)):$.head.shouldRemove(l)!==!1&&M.push(l)}d.push(...g.values());let a=[];for(let l of d){let c=document.createRange().createContextualFragment(l.outerHTML).firstChild;if($.callbacks.beforeNodeAdded(c)!==!1){if("href"in c&&c.href||"src"in c&&c.src){let p,v=new Promise(function(_){p=_});c.addEventListener("load",function(){p()}),a.push(v)}u.appendChild(c),$.callbacks.afterNodeAdded(c),T.push(c)}}for(let l of M)$.callbacks.beforeNodeRemoved(l)!==!1&&(u.removeChild(l),$.callbacks.afterNodeRemoved(l));return $.head.afterHeadMorphed(u,{added:T,kept:E,removed:M}),a}let y=(function(){function u(a,l,c){let{persistentIds:p,idMap:v}=d(a,l),_=A(c),k=_.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(k))throw`Do not understand how to morph style ${k}`;return{target:a,newContent:l,config:_,morphStyle:k,ignoreActive:_.ignoreActive,ignoreActiveValue:_.ignoreActiveValue,restoreFocus:_.restoreFocus,idMap:v,persistentIds:p,pantry:$(),activeElementAndParents:T(a),callbacks:_.callbacks,head:_.head}}function A(a){let l=Object.assign({},e);return Object.assign(l,a),l.callbacks=Object.assign({},e.callbacks,a.callbacks),l.head=Object.assign({},e.head,a.head),l}function $(){let a=document.createElement("div");return a.hidden=!0,document.body.insertAdjacentElement("afterend",a),a}function T(a){let l=[],c=document.activeElement;if(c?.tagName!=="BODY"&&a.contains(c))for(;c&&(l.push(c),c!==a);)c=c.parentElement;return l}function M(a){let l=Array.from(a.querySelectorAll("[id]"));return a.getAttribute?.("id")&&l.push(a),l}function E(a,l,c,p){for(let v of p){let _=v.getAttribute("id");if(l.has(_)){let k=v;for(;k;){let C=a.get(k);if(C==null&&(C=new Set,a.set(k,C)),C.add(_),k===c)break;k=k.parentElement}}}}function d(a,l){let c=M(a),p=M(l),v=g(c,p),_=new Map;E(_,v,a,c);let k=l.__idiomorphRoot||l;return E(_,v,k,p),{persistentIds:v,idMap:_}}function g(a,l){let c=new Set,p=new Map;for(let{id:_,tagName:k}of a)p.has(_)?c.add(_):p.set(_,k);let v=new Set;for(let{id:_,tagName:k}of l)v.has(_)?c.add(_):p.get(_)===k&&v.add(_);for(let _ of c)v.delete(_);return v}return u})(),{normalizeElement:w,normalizeParent:b}=(function(){let u=new WeakSet;function A(E){return E instanceof Document?E.documentElement:E}function $(E){if(E==null)return document.createElement("div");if(typeof E=="string")return $(M(E));if(u.has(E))return E;if(E instanceof Node){if(E.parentNode)return new T(E);{let d=document.createElement("div");return d.append(E),d}}else{let d=document.createElement("div");for(let g of[...E])d.append(g);return d}}class T{constructor(d){this.originalNode=d,this.realParentNode=d.parentNode,this.previousSibling=d.previousSibling,this.nextSibling=d.nextSibling}get childNodes(){let d=[],g=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;g&&g!=this.nextSibling;)d.push(g),g=g.nextSibling;return d}querySelectorAll(d){return this.childNodes.reduce((g,a)=>{if(a instanceof Element){a.matches(d)&&g.push(a);let l=a.querySelectorAll(d);for(let c=0;c<l.length;c++)g.push(l[c])}return g},[])}insertBefore(d,g){return this.realParentNode.insertBefore(d,g)}moveBefore(d,g){return this.realParentNode.moveBefore(d,g)}get __idiomorphRoot(){return this.originalNode}}function M(E){let d=new DOMParser,g=E.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(g.match(/<\/html>/)||g.match(/<\/head>/)||g.match(/<\/body>/)){let a=d.parseFromString(E,"text/html");if(g.match(/<\/html>/))return u.add(a),a;{let l=a.firstChild;return l&&u.add(l),l}}else{let l=d.parseFromString("<body><template>"+E+"</template></body>","text/html").body.querySelector("template").content;return u.add(l),l}}return{normalizeElement:A,normalizeParent:$}})();return{morph:t,defaults:e}})();function Ke(r){if(!r)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(r),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function Tt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Mt(r,e){if(!r)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(r,"text/html"),i=t.querySelector("bn-context"),n=document.querySelector("bn-context");return i?n?(ti(n,i),kt.morph(n,i.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(s,o,f){if(s==="class"&&o.tagName&&o.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function ti(r,e){for(var t=0;t<e.attributes.length;t++){var i=e.attributes[t];i.name!=="class"&&r.getAttribute(i.name)!==i.value&&r.setAttribute(i.name,i.value)}for(var n=r.attributes.length-1;n>=0;n--){var s=r.attributes[n].name;s!=="class"&&(e.hasAttribute(s)||r.removeAttribute(s))}}function Ct(r){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,i()},0))}function i(){document.querySelectorAll("bn-context").forEach(n)}function n(h){var y=getComputedStyle(h),w=h.clientWidth-parseFloat(y.paddingLeft)-parseFloat(y.paddingRight);if(!(w<=0)){var b=h.querySelectorAll(":scope > bn-layout-page");b.forEach(function(u){var A=u.offsetWidth,$=u.offsetHeight;if(!(A<=0)){u.style.setProperty("--bino-fit-scale",String(Math.min(1,w/A))),u.style.setProperty("--bino-fit-w",A+"px"),u.style.setProperty("--bino-fit-h",$+"px");var T=Math.min(b[0].offsetWidth/A,b[0].offsetHeight/$);u.style.setProperty("--bino-print-zoom",String(T<1?T*.99:1))}})}}var s=new ResizeObserver(t);s.observe(r);var o=new ResizeObserver(t);function f(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(h){o.observe(h)}),i()}return{rebind:f,schedule:t}}function Qe(r,e){return new Promise(function(t){var i=performance.now(),n=i,s=[];function o(){var f=performance.now(),{geometry:h,loads:y}=ii(r);(y||h.length!==s.length||h.some(function(u,A){return u!==s[A]}))&&(s=h,n=f);var w=r.querySelector("bn-layout-page"),b=f-n>=60&&(!w||w.offsetWidth>0);b||f-i>=2e3||e?.aborted?t():setTimeout(o,16)}o()})}function ii(r){var e=r.getBoundingClientRect(),t=[],i=document.fonts.status==="loading";function n(s){s.querySelectorAll("*").forEach(function(o){var f=o.getBoundingClientRect();t.push(Math.round((f.x-e.x)*100),Math.round((f.y-e.y)*100),Math.round(f.width*100),Math.round(f.height*100)),(o.complete===!1||o.componentOnReady&&!o.classList.contains("hydrated"))&&(i=!0),o.shadowRoot&&n(o.shadowRoot)})}return n(r),{geometry:t,loads:i}}function Ye(r){return r.type==="number_range"?[r.name,r.name+"_max"]:[r.name]}function V(r,e){var t=new URLSearchParams(r),i=new URLSearchParams;return e.forEach(function(n){t.getAll(n).forEach(function(s){i.append(n,s)})}),i.toString()}function Rt(r,e,t){var i=new URLSearchParams(e);return Object.entries(t).forEach(function([n,s]){i.delete(n),(s||[]).forEach(function(o){i.append(n,o)})}),V(i,r.flatMap(Ye))}function ri(r){return(r.multiple?r.defaults||[]:[r.default??""]).filter(Boolean)}function ue(r,e){var t=new URLSearchParams(e).getAll(r.name);r.multiple||(t=t.slice(0,1));var i=t.filter(Boolean);return!i.length&&!(t.length&&r.allowEmpty)&&(i=ri(r)),[...new Set(i)]}function Ce(r,e){return new URLSearchParams(e).get(r.name+"_max")||""}function Le(r,e){return r.required&&!ue(r,e).length}function Re(r){return r.type==="number_range"&&r.options?.min!==void 0&&r.options?.max!==void 0}function Pe(r,e,t){var{min:i,max:n}=r.options,s=function(o,f){var h=parseFloat(o);return isNaN(h)?f:Math.min(Math.max(h,i),n)};return[s(e,i),s(t,n)]}function Oe(r,e,t){var i=(r.options?.items||[]).filter(function(s){return s.value||!r.multiple}),n=e.filter(function(s){return!i.some(function(o){return o.value===s})});return n.map(function(s){return{value:s,label:s+(r.optionsFailed?"":" ("+t.notListed+")")}}).concat(i.map(function(s){return{value:s.value,label:s.label||s.value}}))}function pe(r){return r.label||r.name}function ie(r,e,t,i){var n=[e[0]||"",t];if(Re(r)&&(n=Pe(r,...n).map(String)),r.type==="number_range")return n=n.map(i.number),n[1]?n[0]?n[0]+" "+i.to+" "+n[1]:i.to+" "+n[1]:n[0];if(r.type==="select"){var s=Oe(r,e,i);return e.length?e.map(function(f){return s.find(function(h){return h.value===f}).label}).join(", "):s.find(function(f){return!f.value})?.label||i.none}if(!e.length)return i.empty;if(r.type==="number")return i.number(e[0]);var o=r.type==="date"?new Date(e[0]+"T00:00"):r.type==="date_time"?new Date(e[0]):NaN;return isNaN(o)?e[0]:o.toLocaleString(i.locale,r.type==="date"?{dateStyle:"medium"}:{dateStyle:"medium",timeStyle:"short"})}function ni(r,e){var[t,i]=[e,""].map(function(n){var s=ue(r,n);if(r.type!=="number_range")return s.sort();var o=[s[0]||"",Ce(r,n)];return Re(r)?Pe(r,...o):o});return t.join(`
`)===i.join(`
`)}var Lt=6;function Pt(r,e,t,i){return r.filter(function(n){return!t[n.name]&&!ni(n,e)}).flatMap(function(n){var s=ue(n,e),o=pe(n)+": ",f=Object.fromEntries(Ye(n).map(function(w){return[w,null]})),h=!n.required;if(n.type!=="select"||!s.length||s.length>Lt){var y=o+(s.length>Lt?i.chosen(s.length):ie(n,s,Ce(n,e),i));return[{param:n.name,text:y,name:y,changes:h?f:null}]}return s.map(function(w){var b=ie(n,[w],"",i),u=s.filter(function(A){return A!==w});return{param:n.name,text:b,name:o+b,changes:u.length?{[n.name]:u}:h?f:null}})})}function Ot(r,e,t){return V(e,r.filter(function(i){return i.required||t[i.name]}).flatMap(Ye))}function W(r){return q`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${r}</svg>`}var B={sidebar:W(q`<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M9 4.5v15"/>`),menu:W(q`<path d="M4 6.5h16M4 12h16M4 17.5h16"/>`),close:W(q`<path d="M6 6l12 12M18 6L6 18"/>`),filter:W(q`<path d="M4 5h16l-6.2 7.4V19l-3.6-2v-4.6z"/>`),lock:W(q`<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`),down:W(q`<path d="M6 9.5l6 6 6-6"/>`),check:W(q`<path d="M5 12.5l4.5 4.5L19 7.5"/>`),less:W(q`<path d="M5.5 12h13"/>`),more:W(q`<path d="M5.5 12h13M12 5.5v13"/>`)};var si={locale:"en-GB",number:function(r){return r},sidebar:"Menu and filters",fold:"Fold the sidebar",unfold:"Open the sidebar",openSheet:"Open menu and filters",close:"Close",menu:"Pages",filters:"Filters",openFilters:function(r){return"Open the filters"+(r?", "+r+" active":"")},readAt:"Data read on",chosen:function(r){return r+" chosen"},none:"No selection",empty:"empty",choose:"Please choose",notListed:"not in the list",optionsFailed:"Options could not be loaded.",badValue:"Enter a valid value.",locked:"cannot be changed here",search:"Search",nothingFound:"Nothing found",to:"to",minimum:"minimum",maximum:"maximum",less:"less",more:"more",activeFilters:"Active filters",remove:function(r){return"Remove "+r},reset:"Reset",resetAll:"Reset all filters",loading:function(r){return"Loading "+(r||"the page")+"."},late:"This takes longer than usual.",cancel:"Cancel",missingTitle:"Required parameters missing",refusedTitle:function(r){return r===1?"This value cannot be used":"These values cannot be used"},refused:function(r,e){return r+': "'+e+'" is not allowed.'},fillIn:["Please fill in the required fields marked with","to view the report."],notFoundTitle:"Page not found",notFound:"There is no page at this address.",chooseInMenu:"Choose a page in the menu.",failedTitle:"This page could not be loaded",failed:"Something went wrong on the server.",tryLater:"Try again later.",errorID:function(r){return"Error ID: "+r+". Please add it when you report this problem."},loadFailedTitle:"The page could not be loaded",notChanged:"The page below has not changed.",tryAgain:"Try again, or reload this page.",noAnswer:"The server did not answer.",tooMany:"Too many requests.",tryIn:function(r){return"Try again in "+r+(r==="1"?" second.":" seconds.")},noReportPage:"The answer is no page of this report.",status:function(r){return"The server answered with HTTP "+r+"."}},oi={locale:"de-DE",number:function(r){return r.replace(".",",")},sidebar:"Men\xFC und Filter",fold:"Seitenleiste einklappen",unfold:"Seitenleiste \xF6ffnen",openSheet:"Men\xFC und Filter \xF6ffnen",close:"Schlie\xDFen",menu:"Seiten",filters:"Filter",openFilters:function(r){return"Filter \xF6ffnen"+(r?", "+r+" aktiv":"")},readAt:"Daten gelesen am",chosen:function(r){return r+" gew\xE4hlt"},none:"Keine Auswahl",empty:"leer",choose:"Bitte w\xE4hlen",notListed:"nicht in der Liste",optionsFailed:"Die Auswahl konnte nicht geladen werden.",badValue:"Bitte einen g\xFCltigen Wert eingeben.",locked:"hier nicht \xE4nderbar",search:"Suchen",nothingFound:"Nichts gefunden",to:"bis",minimum:"Minimum",maximum:"Maximum",less:"weniger",more:"mehr",activeFilters:"Aktive Filter",remove:function(r){return r+" entfernen"},reset:"Zur\xFCcksetzen",resetAll:"Alle Filter zur\xFCcksetzen",loading:function(r){return"L\xE4dt "+(r||"die Seite")+"."},late:"Das dauert l\xE4nger als sonst.",cancel:"Abbrechen",missingTitle:"Es fehlen Angaben",refusedTitle:function(r){return r===1?"Dieser Wert ist nicht m\xF6glich":"Diese Werte sind nicht m\xF6glich"},refused:function(r,e){return r+": \u201E"+e+"\u201C ist nicht erlaubt."},fillIn:["Bitte die Felder mit","ausf\xFCllen, um den Bericht zu sehen."],notFoundTitle:"Seite nicht gefunden",notFound:"Unter dieser Adresse gibt es keine Seite.",chooseInMenu:"Bitte eine Seite im Men\xFC w\xE4hlen.",failedTitle:"Diese Seite konnte nicht geladen werden",failed:"Auf dem Server ist ein Fehler aufgetreten.",tryLater:"Bitte sp\xE4ter noch einmal versuchen.",errorID:function(r){return"Fehler-ID: "+r+". Bitte bei einer Meldung mit angeben."},loadFailedTitle:"Die Seite konnte nicht geladen werden",notChanged:"Die Seite darunter ist unver\xE4ndert.",tryAgain:"Bitte noch einmal versuchen oder diese Seite neu laden.",noAnswer:"Der Server hat nicht geantwortet.",tooMany:"Zu viele Anfragen.",tryIn:function(r){return"Bitte in "+r+(r==="1"?" Sekunde":" Sekunden")+" noch einmal versuchen."},noReportPage:"Die Antwort ist keine Seite dieses Berichts.",status:function(r){return"Der Server hat mit HTTP "+r+" geantwortet."}};function Xe(r){return r==="de"?oi:si}var H=R`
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
  button:disabled {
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
`;var Ze=class extends L{static properties={chips:{type:Array},texts:{type:Object}};static styles=[H,R`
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
  `];render(){return this.chips.length?m`
      <ul aria-label=${this.texts.activeFilters}>
        ${this.chips.map(e=>m`
          <li>${e.text}${e.changes?m`
            <button type="button" aria-label=${this.texts.remove(e.name)} @click=${()=>this._onRemove(e)}>${B.close}</button>`:""}
          </li>`)}
      </ul>
      ${this.chips.some(e=>e.changes)?m`
        <button type="button" class="link" @click=${this._onReset}>${this.texts.reset}</button>`:""}
    `:""}async _onRemove(e){this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e.changes,wait:0},bubbles:!0,composed:!0})),await this.updateComplete,this.renderRoot.activeElement||[...this.renderRoot.querySelectorAll("li button")].at(-1)?.focus()}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-chips",Ze);var{I:tr}=St;var Bt=r=>r.strings===void 0;var ai={},Ht=(r,e=ai)=>r._$AH=e;var re=ee(class extends K{constructor(r){if(super(r),r.type!==I.PROPERTY&&r.type!==I.ATTRIBUTE&&r.type!==I.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!Bt(r))throw Error("`live` bindings can only contain a single expression")}render(r){return r}update(r,[e]){if(e===O||e===S)return e;let t=r.element,i=r.name;if(r.type===I.PROPERTY){if(e===t[i])return O}else if(r.type===I.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(i))return O}else if(r.type===I.ATTRIBUTE&&t.getAttribute(i)===e+"")return O;return Ht(r),e}});var Ut=R`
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
`,Ge=class extends L{static properties={buttonId:{type:String},label:{type:String},required:{type:Boolean},text:{type:String},items:{type:Array},values:{type:Array},multiple:{type:Boolean},describedBy:{type:String},texts:{type:Object},_open:{state:!0},_search:{state:!0},_place:{state:!0}};constructor(){super(),this._open=!1,this._search="",this._place={},this._placePopup=this._placePopup.bind(this),this._onPointerdown=this._onPointerdown.bind(this)}createRenderRoot(){return this}disconnectedCallback(){super.disconnectedCallback(),this.close()}render(){return m`
      <button type="button" class="picker" id=${this.buttonId} aria-haspopup="dialog" aria-expanded=${this._open?"true":"false"}
        aria-describedby=${this.describedBy||S} @click=${this._onToggle} @keydown=${this._onKeydown}>
        <span>${this.label}${this.required?m`<i class="required" aria-hidden="true">*</i>`:""}: <b>${this.text}</b></span>${B.down}
      </button>
      ${this._open?this._renderPopup():""}
    `}_found(){var e=this._search.trim().toLocaleLowerCase();return this.items.filter(function(t){return t.label.toLocaleLowerCase().includes(e)})}_renderPopup(){var e=this._found();return m`
      <div class="popup" role="dialog" aria-label=${this.label} tabindex="-1" style=${te(this._place)}
        @keydown=${this._onKeydown} @focusout=${this._onFocusout}>
        <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
          .value=${re(this._search)} @input=${t=>{this._search=t.target.value}}>
        <ul>${e.map(t=>m`<li>${this._renderItem(t,this.values.includes(t.value))}</li>`)}</ul>
        ${e.length?"":m`<p role="status">${this.texts.nothingFound}</p>`}
      </div>`}_renderItem(e,t){return this.multiple?m`<label><input type="checkbox" value=${e.value} .checked=${re(t)} @change=${()=>this._pick(e)}><span>${e.label}</span></label>`:m`<button type="button" value=${e.value} aria-pressed=${t?"true":"false"} @click=${()=>this._pick(e)}>
      <span>${e.label}</span>${t?B.check:""}</button>`}_pick(e){this.dispatchEvent(new CustomEvent("pick",{detail:e.value})),this.multiple||this.close(!0)}async _onToggle(){if(this._open){this.close(!0);return}this._search="",this._placePopup(),this._open=!0,window.addEventListener("resize",this._placePopup),window.addEventListener("scroll",this._placePopup,!0),document.addEventListener("pointerdown",this._onPointerdown,!0),await this.updateComplete,this.querySelector(window.matchMedia("(pointer: coarse)").matches?".popup":".popup input")?.focus()}close(e){this._open&&(this._open=!1,window.removeEventListener("resize",this._placePopup),window.removeEventListener("scroll",this._placePopup,!0),document.removeEventListener("pointerdown",this._onPointerdown,!0),e&&this.querySelector(".picker").focus())}_placePopup(){var e=this.querySelector(".picker").getBoundingClientRect(),t=6,i=window.innerHeight-e.bottom-2*t,n=e.top-2*t,s=i>=Math.min(300,n),o=Math.max(e.width,240);this._place={width:o+"px",left:Math.max(t,Math.min(e.left,window.innerWidth-o-t))+"px",maxHeight:Math.min(s?i:n,360)+"px",top:s?e.bottom+t+"px":"auto",bottom:s?"auto":window.innerHeight-e.top+t+"px",transformOrigin:s?"50% 0":"50% 100%"}}_onPointerdown(e){e.composedPath().includes(this)||this.close()}_onFocusout(e){e.relatedTarget&&!this.contains(e.relatedTarget)&&this.close()}_onKeydown(e){if(this._open)if(e.key==="Escape")e.stopPropagation(),this.close(!0);else if(e.key==="ArrowDown"||e.key==="ArrowUp"){e.preventDefault();var t=Array.from(this.querySelectorAll(".popup input, .popup li button")),i=t.indexOf(e.target);t[Math.max(0,Math.min(i+(e.key==="ArrowDown"?1:-1),t.length-1))].focus()}else e.key==="Enter"&&e.target.type==="search"&&this._search.trim()&&this._found().length&&(e.preventDefault(),this._pick(this._found()[0]))}};customElements.define("bino-picker",Ge);var li=6,di=20,Je=class extends L{static properties={param:{type:Object},state:{type:Object},epoch:{type:Number},texts:{type:Object},_halfTyped:{state:!0}};static styles=[H,Ut,R`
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
      min-height: 34px;
      padding: 0 12px;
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
  `];constructor(){super(),this._typed=new Map,this._halfTyped=!1}willUpdate(e){e.has("epoch")&&(this._typed.clear(),this._halfTyped=!1,this.renderRoot.querySelectorAll("input").forEach(function(t){t.validity.badInput&&(t.value="")}),this.renderRoot.querySelector("bino-picker")?.close())}render(){var{param:e,state:t,texts:i}=this,n="param-"+e.name,s=this._typed.size>0,o=this._halfTyped?i.badValue:s?"":t.refused?t.refused.reason:t.missing?i.badValue:"",f=[e.description?n+"-desc":"",e.optionsFailed?n+"-options":"",o?n+"-error":""].filter(Boolean).join(" ")||S,h={id:n,label:pe(e),describedBy:f,invalid:!!o};return m`
      ${t.fixed?this._renderLocked(h):this._renderControl(h)}
      ${e.optionsFailed?m`<p class="note error" id="${n}-options">${i.optionsFailed}</p>`:""}
      ${o?m`<p class="note error" id="${n}-error">${o}</p>`:""}
    `}_renderLabel({id:e,label:t},i,n){var s=m`${t}${this.param.required&&!this.state.fixed?m`<span class="required" aria-hidden="true">*</span>`:""}`;return m`
      <div class="label">
        ${n?m`<label for=${n}>${s}</label>`:m`<span id="${e}-label">${s}</span>`}
        ${i?m`<span class="side">${i}</span>`:""}
      </div>
      ${this._renderDescription(e)}`}_renderDescription(e){return this.param.description?m`<p class="note" id="${e}-desc">${this.param.description}</p>`:""}_renderLocked(e){var{param:t,state:i,texts:n}=this;return m`
      ${this._renderLabel(e)}
      <p class="locked" id=${e.id}>${B.lock}<span>${ie(t,i.values,i.max,n)} (${n.locked})</span></p>`}_renderControl(e){var{param:t,state:i}=this,n=t.options||{};switch(t.type){case"select":return this._renderSelect(e);case"number_range":return Re(t)?this._renderSliders(e):this._renderRange(e,n);case"number":return m`
          ${this._renderLabel(e,"",e.id)}
          <div class="fields">
            ${this._renderStep(e,-1,n.min)}
            ${this._renderField(e,"number",t.name,i.values[0],n)}
            ${this._renderStep(e,1,n.max)}
          </div>`;default:{var s=t.type==="date"?"date":t.type==="date_time"?"datetime-local":"text";return m`
          ${this._renderLabel(e,"",e.id)}
          ${this._renderField(e,s,t.name,i.values[0],n)}`}}}_renderField(e,t,i,n,s){return m`<input type=${t} class="field" id=${e.id} name=${i} aria-label=${e.name||S}
      .value=${re(this._typed.get(i)??(n||""))}
      placeholder=${this.param.default??""} min=${s.min??S} max=${s.max??S} step=${s.step??S}
      aria-required=${this.param.required&&i===this.param.name?"true":S} aria-invalid=${e.invalid?"true":"false"}
      aria-describedby=${e.describedBy} autocomplete="off"
      @input=${this._onType} @change=${o=>this._send(o.target,!1)} @blur=${o=>this._send(o.target,!0)} @keydown=${this._onKeydown}>`}_renderStep({label:e},t,i){var{param:n,state:s,texts:o}=this,f=parseFloat(this._typed.get(n.name)??s.values[0]);return m`<button type="button" class="icon-button" tabindex="-1" aria-label="${e}: ${t<0?o.less:o.more}"
      ?disabled=${i!==void 0&&f*t>=i*t} @click=${()=>this._onStep(t)}>
      ${t<0?B.less:B.more}</button>`}_renderRange(e,t){var{param:i,state:n,texts:s}=this,o=e.invalid&&!!n.refused&&n.refused.value!==n.values[0],f=e.invalid&&!(o&&n.refused.value===n.max),h=(y,w,b)=>({...e,id:y,name:e.label+" "+w,invalid:b});return m`
      ${this._renderLabel(e,"",e.id)}
      <div class="fields">
        ${this._renderField(h(e.id,s.minimum,f),"number",i.name,n.values[0],t)}
        <span>${s.to}</span>
        ${this._renderField(h(e.id+"-max",s.maximum,o),"number",i.name+"_max",n.max,t)}
      </div>`}_renderSliders(e){var{param:t,state:i,texts:n}=this,{min:s,max:o,step:f}=t.options,[h,y]=Pe(t,this._typed.get(t.name)??i.values[0],this._typed.get(t.name+"_max")??i.max),w=u=>o>s?(u-s)/(o-s)*100:0,b=(u,A,$,T,M)=>m`
      <input type="range" id=${u} name=${A} class=${M?"above":""} aria-label="${e.label} ${T}"
        min=${s} max=${o} step=${f??1} .value=${re(String($))}
        aria-describedby=${e.describedBy} @input=${this._onSlide} @change=${this._onSlid}>`;return m`
      ${this._renderLabel(e,n.number(String(h))+" "+n.to+" "+n.number(String(y)),e.id)}
      <div class="sliders" style="--from: ${w(h)}%; --rest: ${100-w(y)}%">
        ${b(e.id,t.name,h,n.minimum,w(h)>50)}
        ${b(e.id+"-max",t.name+"_max",y,n.maximum,!1)}
      </div>`}_renderSelect(e){var{param:t,state:i,texts:n}=this,s=Oe(t,i.values,n),o=!i.values.length,f=t.required&&!t.multiple?n.choose:ie(t,[],"",n),h=u=>o?u.value==="":i.values.includes(u.value);if(s.length<=li&&s.every(u=>u.label.length<=di)){var y=Math.max(0,...s.map(u=>u.label.length)),w=!t.multiple&&s.length>1&&s.length*(y*8+20)<=236,b=s.findIndex(h);return m`
        ${this._renderLabel(e,o&&b<0?f:t.multiple?n.chosen(i.values.length):"")}
        <div id=${e.id} class=${w?"segments":"pills"} role="group" aria-labelledby="${e.id}-label" aria-describedby=${e.describedBy}
          style="--count: ${s.length}; --at: ${b}">
          ${w&&b>=0?m`<span class="marker"></span>`:""}
          ${s.map(u=>m`<button type="button" value=${u.value} aria-pressed=${h(u)?"true":"false"}
            @click=${()=>this._onPick(u.value,!0)}>${u.label}</button>`)}
        </div>`}return this._canBeNone()&&!t.multiple&&!s.some(u=>u.value==="")&&s.unshift({value:"",label:n.none}),m`
      ${this._renderDescription(e.id)}
      <bino-picker .buttonId=${e.id} .label=${e.label} .required=${!!t.required}
        .text=${o?f:t.multiple?String(i.values.length):ie(t,i.values,"",n)}
        .items=${s} .values=${o?[""]:i.values} .multiple=${!!t.multiple} .describedBy=${e.describedBy===S?"":e.describedBy}
        .texts=${n} @pick=${u=>this._onPick(u.detail)}></bino-picker>`}_canBeNone(){return!this.param.required&&!this.param.default}_onPick(e,t){var{param:i,state:n,texts:s}=this,o=n.values.filter(y=>y!==e),f=o.length<n.values.length,h;if(i.multiple)h=Oe(i,f?o:o.concat(e),s).map(y=>y.value).filter(y=>y===e?!f:o.includes(y));else{if(f&&!(t&&this._canBeNone()))return;h=f||!e?[]:[e]}!h.length&&i.allowEmpty&&(i.multiple||i.default)&&(h=[""]),this.state={...n,values:h.filter(Boolean),refused:null},this._change({[i.name]:h},i.multiple?400:0)}_onType(e){this._typed.set(e.target.name,e.target.value),this._halfTyped=!1,this.requestUpdate()}_onKeydown(e){e.key==="Enter"&&!e.isComposing&&this._send(e.target,!0)}_send(e,t){var{name:i,value:n,type:s,validity:o}=e;if(!(!this._typed.has(i)&&!o.badInput)){if(o.badInput){this._halfTyped=t;return}if(!(!t&&s.startsWith("date")&&n&&n<"1000")){this._typed.delete(i),this.requestUpdate(),n=n.trim();var f=(i===this.param.name?this.state.values[0]:this.state.max)||"";n!==f&&this._change({[i]:n?[n]:null},0)}}}_onStep(e){var t=this.renderRoot.getElementById("param-"+this.param.name);e<0?t.stepDown():t.stepUp(),this._typed.set(t.name,t.value),this._send(t,!0)}_onSlide(e){var[t,i]=this.renderRoot.querySelectorAll(".sliders input");parseFloat(t.value)>parseFloat(i.value)&&(e.target===t?t.value=i.value:i.value=t.value),this._typed.set(t.name,t.value),this._typed.set(i.name,i.value),this.requestUpdate()}_onSlid(){var e=Object.fromEntries(Array.from(this._typed,([t,i])=>[t,[i]]));this._typed.clear(),this._change(e,0)}_change(e,t){this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e,wait:t},bubbles:!0,composed:!0}))}};customElements.define("bino-filter",Je);var et=class extends L{static properties={params:{type:Array},query:{type:String},pageQuery:{type:String},invalid:{type:Array},fixed:{type:Object},canReset:{type:Boolean},epoch:{type:Number},texts:{type:Object}};static styles=[H,R`
    :host {
      display: block;
    }
    bino-filter + bino-filter {
      margin-top: 16px;
    }
    .link {
      margin-top: 10px;
    }
  `];render(){return m`
      <div role="group" aria-label=${this.texts.filters}>
        ${this.params.map(e=>m`
          <bino-filter .param=${e} .state=${this._stateOf(e)} .epoch=${this.epoch} .texts=${this.texts}></bino-filter>`)}
      </div>
      ${this.canReset?m`<button type="button" class="link" @click=${this._onReset}>${this.texts.resetAll}</button>`:""}
    `}_stateOf(e){var t=this.fixed[e.name];if(t)return{fixed:!0,values:t.filter(Boolean),max:this.fixed[e.name+"_max"]?.[0]||""};var i=[e.name,e.name+"_max"],n=V(this.query,i)===V(this.pageQuery,i);return{values:ue(e,this.query),max:Ce(e,this.query),missing:Le(e,this.query),refused:n&&this.invalid.find(s=>s.name===e.name)}}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-filters",et);var ce=class extends K{constructor(e){if(super(e),this.it=S,e.type!==I.CHILD)throw Error(this.constructor.directiveName+"() can only be used in child bindings")}render(e){if(e===S||e==null)return this._t=void 0,this.it=e;if(e===O)return e;if(typeof e!="string")throw Error(this.constructor.directiveName+"() called with a non-string value");if(e===this.it)return this._t;this.it=e;let t=[e];return t.raw=t,this._t={_$litType$:this.constructor.resultType,strings:t,values:[]}}};ce.directiveName="unsafeHTML",ce.resultType=1;var qt=ee(ce);var tt=class extends L{static properties={markup:{type:String}};static styles=[H,R`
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
    /* A name with a logo before it, and a small line below the name. */
    :host([place="header"]) {
      font-size: 17px;
      font-weight: 700;
      line-height: 1.2;
    }
    :host([place="header"]) img {
      height: 34px;
    }
    :host([place="header"]) p > img:first-child {
      float: left;
      margin-right: 10px;
    }
    :host([place="header"]) p:has(> img:first-child):not(:has(small, br)) {
      line-height: 34px;
    }
  `];render(){return qt(this.markup||"")}updated(){this.renderRoot.querySelectorAll("a[href]").forEach(function(e){!e.protocol.startsWith("http")||e.origin===window.location.origin||(e.target="_blank",e.relList.add("noopener"))})}};customElements.define("bino-markup",tt);function hi(r){var e=r.split(/[^\p{L}\p{N}]+/u).filter(Boolean);return e.length>1?e[0][0]+e[1][0]:(e[0]||r).slice(0,2)}function ui(r){var e=[];return r.forEach(function(t){var i=e.at(-1);i&&i.title===t.group?i.entries.push(t):e.push({title:t.group,entries:[t]})}),e}var it=class extends L{static properties={entries:{type:Array},current:{type:Object},loading:{type:Boolean},query:{type:String},folded:{type:Boolean,reflect:!0},texts:{type:Object},_tip:{state:!0}};static styles=[H,R`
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
      pointer-events: none;
    }
    @media (pointer: coarse) {
      a {
        min-height: 44px;
      }
    }
  `];constructor(){super(),this.entries=[],this._tip=null,this._resize=new ResizeObserver(this._placeMarker.bind(this))}render(){return m`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${ui(this.entries).map(e=>m`
          <div class="group">
            ${e.title?m`<h2>${e.title}</h2>`:""}
            <ul>${e.entries.map(t=>this._renderEntry(t))}</ul>
          </div>`)}
      </nav>
      ${this.folded&&this._tip?m`<span id="tip" aria-hidden="true" style=${te(this._tip.place)}>${this._tip.title}</span>`:""}
    `}_renderEntry(e){var t=e===this.current,i=t&&this.loading,n=V(this.query,e.params||[]),s=f=>this._showTip(f.currentTarget,e.title),o=()=>{this._tip=null};return m`
      <li>
        <a href=${e.path+(n?"?"+n:"")} aria-current=${t?"page":S} aria-busy=${i?"true":S}
          @pointerenter=${s} @pointerleave=${o} @focus=${s} @blur=${o}>
          <span class="initials" aria-hidden="true">${hi(e.title)}</span>
          <span class="title ${this.folded?"hidden-text":""}">${e.title}</span>
          ${i?m`<span class="spinner"></span>`:""}
        </a>
      </li>`}firstUpdated(){this._resize.observe(this.renderRoot.querySelector("nav"))}updated(){this._placeMarker()}_placeMarker(){var e=this.renderRoot.getElementById("marker"),t=this.renderRoot.querySelector("a[aria-current]");e.hidden=!t||!t.offsetHeight,!e.hidden&&(e.style.left=t.offsetLeft+"px",e.style.top=t.offsetTop+"px",e.style.width=t.offsetWidth+"px",e.style.height=t.offsetHeight+"px",e.offsetTop,e.classList.add("placed"))}_showTip(e,t){var i=e.getBoundingClientRect();this._tip={title:t,place:{left:i.right+16+"px",top:i.top+i.height/2+"px"}}}_onKeydown(e){e.key==="Escape"&&(this._tip=null)}};customElements.define("bino-menu",it);var rt=class extends L{static properties={text:{type:String},late:{type:Boolean},texts:{type:Object}};static styles=[H,R`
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
  `];render(){return m`
      ${this.text?m`<span class="spinner"></span>`:""}
      <p role="status" aria-live="polite">${this.text}${this.late?" "+this.texts.late:""}</p>
      ${this.late?m`<button type="button" @click=${this._onCancel}>${this.texts.cancel}</button>`:""}
    `}_onCancel(){this.dispatchEvent(new CustomEvent("bino-cancel",{bubbles:!0,composed:!0}))}};customElements.define("bino-status",rt);var P=window.__binoServeConfig||{},st=P.menu||[],N=P.queryParams||[],Be=P.missingParams||[],ne=P.invalidParams||[],fe=P.fixedParams||{},F=P.currentPath||"/",Ft=P.currentURL||"/",me=P.readAt,He=P.initialContextBase64||"",x=Xe(document.documentElement.lang),Nt="bino-serve-folded";function ge(){return window.location.pathname+window.location.search}function _e(r){return new URL(r,window.location.origin).pathname}function be(r){return st.find(function(e){return _e(e.path)===_e(r)})}function It(r,e){return e?r+"?"+e:r}function pi(){for(var r=document.activeElement;r?.shadowRoot?.activeElement;)r=r.shadowRoot.activeElement;return r}function ci(r){var e=document.createElement("p");return e.textContent=r,e.outerHTML}function fi(){try{return!!window.localStorage.getItem(Nt)}catch{return!1}}function nt(r){return new Promise(function(e){setTimeout(e,r)})}function ve(r,e,t){return Object.assign(new Error(r),{help:e,id:t})}async function Dt(r,e){try{var t=await fetch(r,{headers:{"X-Requested-With":"bino-serve"},signal:e});return{response:t,text:await t.text()}}catch{throw ve(x.noAnswer)}}async function mi(r,e){await Promise.all(Array.from(r.querySelectorAll("bn-dataset[src], bn-datasource[src]"),async function(t){var i=await Dt(t.getAttribute("src"),e);i.response.ok&&(t.textContent=i.text,t.removeAttribute("src"))}))}var ot=class extends L{static properties={narrow:{type:Boolean,reflect:!0},folded:{type:Boolean,reflect:!0},sheetOpen:{type:Boolean,reflect:!0,attribute:"sheet-open"},chromeless:{type:Boolean,reflect:!0},_path:{state:!0},_query:{state:!0},_epoch:{state:!0},_loading:{state:!0},_busy:{state:!0},_covered:{state:!0},_loadingText:{state:!0},_late:{state:!0}};static styles=[H,R`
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
    #side, #bar, bino-status {
      font: 15px/1.45 var(--bino-font-sans);
    }
    #side, #bar {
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
      background: var(--bino-gray-100);
      border: 1px solid var(--bino-border);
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
      #scrim,
      bino-status {
        display: none !important;
      }
    }
  `];constructor(){super(),this._mq=window.matchMedia("(min-width: 1024px)"),this._syncMode(),this.chromeless=!1,this._path=F,this._query=window.location.search,this._epoch=0,this._loading=!1,this._busy=!1,this._covered=!1,this._emptyPage={},this._loadingText="",this._late=!1,this._timers=[],this._load=null,this._next=null}render(){var e=be(this._path),t=Pt(N,this._query,fe,x),i=t.some(function(o){return o.changes}),n=new Set(t.map(function(o){return o.param})).size,s=this.narrow&&this.sheetOpen;return m`
      <aside id="side" aria-label=${x.sidebar} role=${this.narrow?"dialog":S} aria-modal=${this.narrow?"true":S}
        ?inert=${this.narrow&&!this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${P.shell?.header||ci(P.shell?.title||"")}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded?"false":"true"} title=${this.folded?x.unfold:x.fold}
            aria-label=${this.folded?x.unfold:x.fold} @click=${()=>this._setFolded(!this.folded)}>${B.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${x.close} @click=${this._closeSheet}>${B.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${st} .current=${e} .loading=${this._loading&&e!==be(F)} .query=${this._query}
            .folded=${this.folded} .texts=${x}></bino-menu>
          <bino-filters ?hidden=${this.folded||!N.length} .params=${N} .query=${this._query}
            .pageQuery=${new URL(this._shownURL||Ft,window.location.origin).search} .invalid=${ne} .fixed=${fe}
            .canReset=${i} .epoch=${this._epoch} .texts=${x}></bino-filters>
          <div id="open-filters" ?hidden=${!this.folded||!N.length}>
            <button type="button" class="icon-button" title=${x.openFilters(0)} aria-label=${x.openFilters(n)}
              @click=${this._openFilters}>${B.filter}${n?m`<span class="count">${n}</span>`:""}</button>
          </div>
          <p id="read-at" ?hidden=${this.folded||!me}>${me?m`${x.readAt} <time datetime=${me}>${new Date(me).toLocaleString(x.locale,{dateStyle:"medium",timeStyle:"short"})}</time>`:""}</p>
        </div>
        <bino-markup id="footer" ?hidden=${this.folded||!P.shell?.footer} .markup=${P.shell?.footer}></bino-markup>
      </aside>
      <header id="bar" ?inert=${s}>
        <button id="open-sheet" type="button" class="icon-button" ?hidden=${!this.narrow} aria-haspopup="dialog" aria-controls="side"
          aria-expanded=${this.sheetOpen?"true":"false"} aria-label=${x.openSheet} @click=${this._openSheet}>${B.menu}</button>
        <h1 tabindex="-1">${e?e.title:x.notFoundTitle}</h1>
        <bino-chips ?hidden=${!t.length} .chips=${t} .texts=${x}></bino-chips>
      </header>
      <main id="content" ?inert=${s}>
        <div id="outlet" aria-busy=${this._loading?"true":"false"} ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered?"shown":""} aria-hidden="true"><div style=${te(this._emptyPage)}></div></div>
        ${this._busy?m`<div id="progress" aria-hidden="true"></div>`:""}
      </main>
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${x}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `}firstUpdated(){this._outlet=this.renderRoot.getElementById("outlet"),this._fit=Ct(this._outlet),this._pageIsShown(),this._mq.addEventListener("change",this._syncMode.bind(this)),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-change",this._onChange.bind(this)),this.addEventListener("bino-reset",this._onReset.bind(this)),this.addEventListener("bino-cancel",this._cancelLoad.bind(this)),this._initContent()}_pageIsShown(){this._shownURL=ge(),this._shownEntry=history.state,this._path=F,this._query=window.location.search,this._loading=!1,this.chromeless=!st.length&&!N.length,this.requestUpdate()}_syncMode(){this.narrow=!this._mq.matches,this.sheetOpen=!1,this.folded=!this.narrow&&fi()}_setFolded(e){this.folded=e;try{window.localStorage.setItem(Nt,e?"1":"")}catch{}}async _openFilters(){this._setFolded(!1),await this.updateComplete,this.renderRoot.getElementById("fold").focus()}async _openSheet(){this.sheetOpen=!0,await this.updateComplete,this.renderRoot.getElementById("close").focus()}async _closeSheet(){this.sheetOpen&&(this.sheetOpen=!1,await this.updateComplete,this.renderRoot.getElementById("open-sheet").focus())}_onKeydown(e){e.key==="Escape"&&this._closeSheet()}_initContent(){if(this._started=Tt(),P.error){this._showPageError(P.error);return}if(Be&&Be.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}this._started=this._started.then(this._injectInitialContent.bind(this))}_injectInitialContent(){if(He){var e=Ke(He),t=new DOMParser;Mt(e,t),He=null,this._fit.rebind()}}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),Me(m`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){this.querySelectorAll("bn-context").forEach(function(e){e.remove()}),this._removeBanners()}_showMissingParamsMessage(){this._clearPage(),this._addBanner(m`
      <strong>${ne.length?x.refusedTitle(ne.length):x.missingTitle}</strong>
      ${ne.map(function(e){var t=N.find(function(i){return i.name===e.name});return m`<p>${x.refused(pe(t),e.value)} ${e.reason}</p>`})}
      ${Be.length>ne.length?m`<p>${x.fillIn[0]} <span class="required">*</span> ${x.fillIn[1]}</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(m`
      ${e.status===404?m`<strong>${x.notFoundTitle}</strong><p>${x.notFound} ${x.chooseInMenu}</p>`:m`<strong>${x.failedTitle}</strong><p>${x.failed} ${x.tryLater}</p>`}
      <p>${x.errorID(e.id)}</p>`)}_onChange(e){this._applyQuery(Rt(N,this._query,e.detail.changes),e.detail.wait)}_onReset(){this._applyQuery(Ot(N,this._query,fe),0)}async _applyQuery(e,t){var i=It(F,e),n=document.activeElement!==document.body;N.some(function(s){return!fe[s.name]&&Le(s,e)})?(this._stopLoad(),this._endFeedback(),this._loading=!1,this._path=F,this._query=e):i===this._shownURL&&!P.error?(this._load&&this._cancelLoad(),this._query=e):i!==this._load?.url&&this._loadContent(i,!0,t),await this.updateComplete,n&&document.activeElement===document.body&&this._focusStart()}_follow(e,t){if(this._closeSheet(),e!==be(F)){var i=new URLSearchParams(t),n=(e.params||[]).filter(function(s){return!i.has(s)&&!i.has(s.replace(/_max$/,""))});t=[V(this._query,n),i.toString()].filter(Boolean).join("&")}this._navigateTo(It(e.path,t.replace(/^\?/,"")))}_navigateTo(e){this._loadContent(e,!0)}async _loadContent(e,t,i){this._load||(this._focused=pi()),this._stopLoad();var n=new AbortController;this._load={stop:n,url:e,isBack:!t};var s=_e(e)===_e(F);this._showTarget(e,s),this._startFeedback(e,s);try{if(i&&await nt(i),n.signal.aborted)return;if(P.error){this._loadWhole(e,t);return}var o=await this._fetchPage(e,n.signal,!0);if(n.signal.aborted)return;if(o.config.version!==P.version){this._loadWhole(e,t);return}if(o.report&&(await mi(o.report,n.signal),await this._drawHidden(o.report,n.signal),n.signal.aborted))return}catch(f){if(n.signal.aborted)return;console.error("bino: navigation failed",f),this._cancelLoad(),this._showLoadError(f);return}Be=o.config.missingParams||[],ne=o.config.invalidParams||[],fe=o.config.fixedParams||{},N=o.config.queryParams||[],F=o.config.currentPath||F,me=o.config.readAt,document.documentElement.lang=o.language,x=Xe(o.language),o.report?(this._shownReport()||this._closeSheet(),this._swap(s&&t)):this._showMissingParamsMessage(),t&&e!==ge()&&history.pushState(history.state+1,"",e),document.title=o.title,this._load=null,this._endFeedback(),this._pageIsShown(),i===void 0&&this._epoch++,this._restoreFocus()}_loadWhole(e,t){var i=this;this._load.stop.signal.addEventListener("abort",function(){window.stop()}),window.addEventListener("pagehide",function(){i._load=null,i._giveUp()},{once:!0}),t?window.location.assign(e):window.location.reload()}async _fetchPage(e,t,i){var{response:n,text:s}=await Dt(e,t),o=n.headers.get("Retry-After");if(i&&n.status===503&&o&&o<=30)return await nt(o*1e3),this._fetchPage(e,t,!1);if(n.status===429)throw ve(x.tooMany,o>0?x.tryIn(o):x.tryLater);var f=new DOMParser,h=f.parseFromString(s,"text/html"),y=h.getElementById("bino-serve-config")?.textContent||"",w=y.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);if(!w)throw ve(n.ok?x.noReportPage:x.status(n.status));var b=JSON.parse(w[1]);if(b.error)throw b.error.status===404?ve(x.notFound,x.chooseInMenu,b.error.id):ve(x.failed,x.tryLater,b.error.id);var u=f.parseFromString(Ke(b.initialContextBase64),"text/html").querySelector("bn-context");return{config:b,title:h.title,language:h.documentElement.lang,report:u}}_shownReport(){return this.querySelector("bn-context:not(.bino-next, .bino-old)")}async _drawHidden(e,t){if(await Promise.race([this._started,nt(2e3)]),!t.aborted){He="";var i=this._shownReport();this._oldSeparator=i&&i.getAttribute("group-separator"),this._mustCover=!!i&&this._oldSeparator!==e.getAttribute("group-separator"),this._mustCover&&(this._covered=this._measurePage(),i.removeAttribute("group-separator")),e.classList.add("bino-next"),e.inert=!0,this._next=e,this._paper=document.createElement("style"),this._paper.textContent=Array.from(document.querySelectorAll("style[data-bn-page-size]"),function(n){return n.textContent}).pop()||"",e.append(this._paper),this.prepend(e),this._fit.rebind(),await Qe(e,t)}}_swap(e){var t=this._next,i=this._shownReport(),n=this._outlet,s=e?n.scrollTop:0,o=i&&i.getBoundingClientRect().top;if(this._next=null,this._paper.remove(),this._removeBanners(),t.classList.remove("bino-next"),t.inert=!1,i&&this._covered)i.remove();else if(i){i.classList.add("bino-old"),i.inert=!0;var f=this._fit;setTimeout(function(){i.remove(),f.rebind()},200)}if(this._fit.rebind(),n.scrollTop=s,i){var h=o-n.getBoundingClientRect().top+n.scrollTop;i.style.top=h+"px",i.style.height=Math.max(0,Math.max(t.offsetHeight,n.clientHeight)-h)+"px"}}_showTarget(e,t){this._path=t?F:_e(e),t&&(this._query=new URL(e,window.location.origin).search),this._loading=!0}_startFeedback(e,t){var i=this,n=be(e)?.title;this._timers.forEach(clearTimeout),this._loadingText="",this._late=!1,this._mustCover=!1,this._timers=[setTimeout(function(){i._busy=!0,i._covered=(!t||i._mustCover)&&i._measurePage();var s=i._shownReport();s&&s.classList.toggle("bino-pale",!i._covered)},100),setTimeout(function(){i._loadingText=x.loading(n)},600),setTimeout(function(){i._late=!0},3e3)]}_endFeedback(){this._timers.forEach(clearTimeout),this._busy=!1,this._covered=!1,this._loadingText="",this._late=!1;var e=this._shownReport();e&&e.classList.remove("bino-pale")}_measurePage(){var e=Array.from(this.querySelectorAll("bn-context:not(.bino-next, .bino-old) > bn-layout-page"),function(n){return n.getBoundingClientRect()}),t=this._outlet.getBoundingClientRect(),i=e.find(function(n){return n.bottom>t.top});return i?(this._emptyPage={top:e[0].top-t.top+this._outlet.scrollTop+"px",left:i.left-t.left+"px",width:i.width+"px",height:i.height+"px"},!0):!1}_stopLoad(){if(this._load&&(this._load.stop.abort(),this._load=null,this._next)){this._next.remove(),this._next=null;var e=this._shownReport();if(e){this._oldSeparator&&e.setAttribute("group-separator",this._oldSeparator);var t=document.createComment("");e.append(t),t.remove()}this._fit.rebind()}}async _giveUp(){if(this._stopLoad(),this._endFeedback(),this._path=F,this._query=new URL(this._shownURL,window.location.origin).search,this._loading=!1,this._mustCover){if(this._covered=this._measurePage(),await Qe(this._shownReport()),this._load)return;this._covered=!1}this._restoreFocus()}async _restoreFocus(){await this.updateComplete,document.activeElement===document.body&&(this._focused.focus({preventScroll:!0}),this._focused!==document.body&&document.activeElement===document.body&&this._focusStart())}_focusStart(){this.renderRoot.querySelector(this.sheetOpen?"#close":"h1").focus({preventScroll:!0})}_cancelLoad(){if(this._giveUp(),this._shownURL!==ge()){var e=this._shownEntry-history.state;e?history.go(e):history.replaceState(history.state,"",this._shownURL)}}_onPopState(){if(this._shownURL!==ge()){this._loadContent(ge(),!1);return}history.state===null&&history.replaceState(this._shownEntry+1,""),this._shownEntry=history.state,this._load?.isBack&&this._giveUp()}_showLoadError(e){this._loadError&&this._loadError.remove(),this._loadError=this._addBanner(m`
      <strong>${x.loadFailedTitle}</strong>
      <p>${e.message} ${e.help||x.tryAgain}</p>
      ${e.id?m`<p>${x.errorID(e.id)}</p>`:""}
      <p>${x.notChanged}</p>`)}};customElements.define("bino-serve-shell",ot);document.addEventListener("click",function(r){if(!(r.defaultPrevented||r.button||r.metaKey||r.ctrlKey||r.shiftKey||r.altKey)){var e=r.composedPath().find(function(o){return o.matches?.("a[href]")});if(!(!e||(e.getAttribute("target")||"_self")!=="_self")){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var i=new URL(t,window.location.origin),n=be(i.pathname),s=document.querySelector("bino-serve-shell");n&&s&&(r.preventDefault(),s._follow(n,i.search))}}}});window.addEventListener("popstate",function(){var r=document.querySelector("bino-serve-shell");r&&r._onPopState()});P.error||history.replaceState(history.state||0,"",Ft+window.location.hash);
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
