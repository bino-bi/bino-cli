var Ae=globalThis,Se=Ae.ShadowRoot&&(Ae.ShadyCSS===void 0||Ae.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,Fe=Symbol(),ht=new WeakMap,de=class{constructor(e,t,i){if(this._$cssResult$=!0,i!==Fe)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(Se&&e===void 0){let i=t!==void 0&&t.length===1;i&&(e=ht.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),i&&ht.set(t,e))}return e}toString(){return this.cssText}},ut=r=>new de(typeof r=="string"?r:r+"",void 0,Fe),L=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((i,n,s)=>i+(o=>{if(o._$cssResult$===!0)return o.cssText;if(typeof o=="number")return o;throw Error("Value passed to 'css' function must be a 'css' function result: "+o+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+r[s+1],r[0]);return new de(t,r,Fe)},pt=(r,e)=>{if(Se)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let i=document.createElement("style"),n=Ae.litNonce;n!==void 0&&i.setAttribute("nonce",n),i.textContent=t.cssText,r.appendChild(i)}},Ie=Se?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let i of e.cssRules)t+=i.cssText;return ut(t)})(r):r;var{is:Vt,defineProperty:Wt,getOwnPropertyDescriptor:Kt,getOwnPropertyNames:Qt,getOwnPropertySymbols:Yt,getPrototypeOf:Gt}=Object,Ee=globalThis,ct=Ee.trustedTypes,Xt=ct?ct.emptyScript:"",Zt=Ee.reactiveElementPolyfillSupport,he=(r,e)=>r,Ne={toAttribute(r,e){switch(e){case Boolean:r=r?Xt:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},mt=(r,e)=>!Vt(r,e),ft={attribute:!0,type:String,converter:Ne,reflect:!1,useDefault:!1,hasChanged:mt};Symbol.metadata??=Symbol("metadata"),Ee.litPropertyMetadata??=new WeakMap;var j=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=ft){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let i=Symbol(),n=this.getPropertyDescriptor(e,i,t);n!==void 0&&Wt(this.prototype,e,n)}}static getPropertyDescriptor(e,t,i){let{get:n,set:s}=Kt(this.prototype,e)??{get(){return this[t]},set(o){this[t]=o}};return{get:n,set(o){let u=n?.call(this);s?.call(this,o),this.requestUpdate(e,u,i)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??ft}static _$Ei(){if(this.hasOwnProperty(he("elementProperties")))return;let e=Gt(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(he("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(he("properties"))){let t=this.properties,i=[...Qt(t),...Yt(t)];for(let n of i)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[i,n]of t)this.elementProperties.set(i,n)}this._$Eh=new Map;for(let[t,i]of this.elementProperties){let n=this._$Eu(t,i);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let i=new Set(e.flat(1/0).reverse());for(let n of i)t.unshift(Ie(n))}else e!==void 0&&t.push(Ie(e));return t}static _$Eu(e,t){let i=t.attribute;return i===!1?void 0:typeof i=="string"?i:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let i of t.keys())this.hasOwnProperty(i)&&(e.set(i,this[i]),delete this[i]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return pt(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,i){this._$AK(e,i)}_$ET(e,t){let i=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,i);if(n!==void 0&&i.reflect===!0){let s=(i.converter?.toAttribute!==void 0?i.converter:Ne).toAttribute(t,i.type);this._$Em=e,s==null?this.removeAttribute(n):this.setAttribute(n,s),this._$Em=null}}_$AK(e,t){let i=this.constructor,n=i._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let s=i.getPropertyOptions(n),o=typeof s.converter=="function"?{fromAttribute:s.converter}:s.converter?.fromAttribute!==void 0?s.converter:Ne;this._$Em=n;let u=o.fromAttribute(t,s.type);this[n]=u??this._$Ej?.get(n)??u,this._$Em=null}}requestUpdate(e,t,i,n=!1,s){if(e!==void 0){let o=this.constructor;if(n===!1&&(s=this[e]),i??=o.getPropertyOptions(e),!((i.hasChanged??mt)(s,t)||i.useDefault&&i.reflect&&s===this._$Ej?.get(e)&&!this.hasAttribute(o._$Eu(e,i))))return;this.C(e,t,i)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:i,reflect:n,wrapped:s},o){i&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,o??t??this[e]),s!==!0||o!==void 0)||(this._$AL.has(e)||(this.hasUpdated||i||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,s]of this._$Ep)this[n]=s;this._$Ep=void 0}let i=this.constructor.elementProperties;if(i.size>0)for(let[n,s]of i){let{wrapped:o}=s,u=this[n];o!==!0||this._$AL.has(n)||u===void 0||this.C(n,void 0,s,u)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(i=>i.hostUpdate?.()),this.update(t)):this._$EM()}catch(i){throw e=!1,this._$EM(),i}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};j.elementStyles=[],j.shadowRootOptions={mode:"open"},j[he("elementProperties")]=new Map,j[he("finalized")]=new Map,Zt?.({ReactiveElement:j}),(Ee.reactiveElementVersions??=[]).push("2.1.2");var ze=globalThis,gt=r=>r,ke=ze.trustedTypes,bt=ke?ke.createPolicy("lit-html",{createHTML:r=>r}):void 0,je="$lit$",V=`lit$${Math.random().toFixed(9).slice(2)}$`,Ve="?"+V,Jt=`<${Ve}>`,X=document,pe=()=>X.createComment(""),ce=r=>r===null||typeof r!="object"&&typeof r!="function",We=Array.isArray,wt=r=>We(r)||typeof r?.[Symbol.iterator]=="function",De=`[ 	
\f\r]`,ue=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,vt=/-->/g,_t=/>/g,Y=RegExp(`>|${De}(?:([^\\s"'>=/]+)(${De}*=${De}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),yt=/'/g,xt=/"/g,At=/^(?:script|style|textarea|title)$/i,Ke=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),f=Ke(1),F=Ke(2),xi=Ke(3),O=Symbol.for("lit-noChange"),S=Symbol.for("lit-nothing"),$t=new WeakMap,G=X.createTreeWalker(X,129);function St(r,e){if(!We(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return bt!==void 0?bt.createHTML(e):e}var Et=(r,e)=>{let t=r.length-1,i=[],n,s=e===2?"<svg>":e===3?"<math>":"",o=ue;for(let u=0;u<t;u++){let h=r[u],v,$,g=-1,m=0;for(;m<h.length&&(o.lastIndex=m,$=o.exec(h),$!==null);)m=o.lastIndex,o===ue?$[1]==="!--"?o=vt:$[1]!==void 0?o=_t:$[2]!==void 0?(At.test($[2])&&(n=RegExp("</"+$[2],"g")),o=Y):$[3]!==void 0&&(o=Y):o===Y?$[0]===">"?(o=n??ue,g=-1):$[1]===void 0?g=-2:(g=o.lastIndex-$[2].length,v=$[1],o=$[3]===void 0?Y:$[3]==='"'?xt:yt):o===xt||o===yt?o=Y:o===vt||o===_t?o=ue:(o=Y,n=void 0);let A=o===Y&&r[u+1].startsWith("/>")?" ":"";s+=o===ue?h+Jt:g>=0?(i.push(v),h.slice(0,g)+je+h.slice(g)+V+A):h+V+(g===-2?u:A)}return[St(r,s+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),i]},fe=class r{constructor({strings:e,_$litType$:t},i){let n;this.parts=[];let s=0,o=0,u=e.length-1,h=this.parts,[v,$]=Et(e,t);if(this.el=r.createElement(v,i),G.currentNode=this.el.content,t===2||t===3){let g=this.el.content.firstChild;g.replaceWith(...g.childNodes)}for(;(n=G.nextNode())!==null&&h.length<u;){if(n.nodeType===1){if(n.hasAttributes())for(let g of n.getAttributeNames())if(g.endsWith(je)){let m=$[o++],A=n.getAttribute(g).split(V),w=/([.?@])?(.*)/.exec(m);h.push({type:1,index:s,name:w[2],strings:A,ctor:w[1]==="."?Me:w[1]==="?"?Ce:w[1]==="@"?Re:J}),n.removeAttribute(g)}else g.startsWith(V)&&(h.push({type:6,index:s}),n.removeAttribute(g));if(At.test(n.tagName)){let g=n.textContent.split(V),m=g.length-1;if(m>0){n.textContent=ke?ke.emptyScript:"";for(let A=0;A<m;A++)n.append(g[A],pe()),G.nextNode(),h.push({type:2,index:++s});n.append(g[m],pe())}}}else if(n.nodeType===8)if(n.data===Ve)h.push({type:2,index:s});else{let g=-1;for(;(g=n.data.indexOf(V,g+1))!==-1;)h.push({type:7,index:s}),g+=V.length-1}s++}}static createElement(e,t){let i=X.createElement("template");return i.innerHTML=e,i}};function Z(r,e,t=r,i){if(e===O)return e;let n=i!==void 0?t._$Co?.[i]:t._$Cl,s=ce(e)?void 0:e._$litDirective$;return n?.constructor!==s&&(n?._$AO?.(!1),s===void 0?n=void 0:(n=new s(r),n._$AT(r,t,i)),i!==void 0?(t._$Co??=[])[i]=n:t._$Cl=n),n!==void 0&&(e=Z(r,n._$AS(r,e.values),n,i)),e}var Te=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:i}=this._$AD,n=(e?.creationScope??X).importNode(t,!0);G.currentNode=n;let s=G.nextNode(),o=0,u=0,h=i[0];for(;h!==void 0;){if(o===h.index){let v;h.type===2?v=new te(s,s.nextSibling,this,e):h.type===1?v=new h.ctor(s,h.name,h.strings,this,e):h.type===6&&(v=new Le(s,this,e)),this._$AV.push(v),h=i[++u]}o!==h?.index&&(s=G.nextNode(),o++)}return G.currentNode=X,n}p(e){let t=0;for(let i of this._$AV)i!==void 0&&(i.strings!==void 0?(i._$AI(e,i,t),t+=i.strings.length-2):i._$AI(e[t])),t++}},te=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,i,n){this.type=2,this._$AH=S,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=i,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=Z(this,e,t),ce(e)?e===S||e==null||e===""?(this._$AH!==S&&this._$AR(),this._$AH=S):e!==this._$AH&&e!==O&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):wt(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==S&&ce(this._$AH)?this._$AA.nextSibling.data=e:this.T(X.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:i}=e,n=typeof i=="number"?this._$AC(e):(i.el===void 0&&(i.el=fe.createElement(St(i.h,i.h[0]),this.options)),i);if(this._$AH?._$AD===n)this._$AH.p(t);else{let s=new Te(n,this),o=s.u(this.options);s.p(t),this.T(o),this._$AH=s}}_$AC(e){let t=$t.get(e.strings);return t===void 0&&$t.set(e.strings,t=new fe(e)),t}k(e){We(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,i,n=0;for(let s of e)n===t.length?t.push(i=new r(this.O(pe()),this.O(pe()),this,this.options)):i=t[n],i._$AI(s),n++;n<t.length&&(this._$AR(i&&i._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let i=gt(e).nextSibling;gt(e).remove(),e=i}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},J=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,i,n,s){this.type=1,this._$AH=S,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=s,i.length>2||i[0]!==""||i[1]!==""?(this._$AH=Array(i.length-1).fill(new String),this.strings=i):this._$AH=S}_$AI(e,t=this,i,n){let s=this.strings,o=!1;if(s===void 0)e=Z(this,e,t,0),o=!ce(e)||e!==this._$AH&&e!==O,o&&(this._$AH=e);else{let u=e,h,v;for(e=s[0],h=0;h<s.length-1;h++)v=Z(this,u[i+h],t,h),v===O&&(v=this._$AH[h]),o||=!ce(v)||v!==this._$AH[h],v===S?e=S:e!==S&&(e+=(v??"")+s[h+1]),this._$AH[h]=v}o&&!n&&this.j(e)}j(e){e===S?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Me=class extends J{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===S?void 0:e}},Ce=class extends J{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==S)}},Re=class extends J{constructor(e,t,i,n,s){super(e,t,i,n,s),this.type=5}_$AI(e,t=this){if((e=Z(this,e,t,0)??S)===O)return;let i=this._$AH,n=e===S&&i!==S||e.capture!==i.capture||e.once!==i.once||e.passive!==i.passive,s=e!==S&&(i===S||n);n&&this.element.removeEventListener(this.name,this,i),s&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Le=class{constructor(e,t,i){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=i}get _$AU(){return this._$AM._$AU}_$AI(e){Z(this,e)}},kt={M:je,P:V,A:Ve,C:1,L:Et,R:Te,D:wt,V:Z,I:te,H:J,N:Ce,U:Re,B:Me,F:Le},ei=ze.litHtmlPolyfillSupport;ei?.(fe,te),(ze.litHtmlVersions??=[]).push("3.3.2");var Pe=(r,e,t)=>{let i=t?.renderBefore??e,n=i._$litPart$;if(n===void 0){let s=t?.renderBefore??null;i._$litPart$=n=new te(e.insertBefore(pe(),s),s,void 0,t??{})}return n._$AI(r),n};var Qe=globalThis,R=class extends j{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=Pe(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return O}};R._$litElement$=!0,R.finalized=!0,Qe.litElementHydrateSupport?.({LitElement:R});var ti=Qe.litElementPolyfillSupport;ti?.({LitElement:R});(Qe.litElementVersions??=[]).push("4.2.2");var I={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},ie=r=>(...e)=>({_$litDirective$:r,values:e}),Q=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,i){this._$Ct=e,this._$AM=t,this._$Ci=i}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var Tt="important",ii=" !"+Tt,re=ie(class extends Q{constructor(r){if(super(r),r.type!==I.ATTRIBUTE||r.name!=="style"||r.strings?.length>2)throw Error("The `styleMap` directive must be used in the `style` attribute and must be the only part in the attribute.")}render(r){return Object.keys(r).reduce((e,t)=>{let i=r[t];return i==null?e:e+`${t=t.includes("-")?t:t.replace(/(?:^(webkit|moz|ms|o)|)(?=[A-Z])/g,"-$&").toLowerCase()}:${i};`},"")}update(r,[e]){let{style:t}=r.element;if(this.ft===void 0)return this.ft=new Set(Object.keys(e)),this.render(e);for(let i of this.ft)e[i]==null&&(this.ft.delete(i),i.includes("-")?t.removeProperty(i):t[i]=null);for(let i in e){let n=e[i];if(n!=null){this.ft.add(i);let s=typeof n=="string"&&n.endsWith(ii);i.includes("-")||s?t.setProperty(i,s?n.slice(0,-11):n,s?Tt:""):t[i]=n}}return O}});var Mt=(function(){"use strict";let r=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:r,afterNodeAdded:r,beforeNodeMorphed:r,afterNodeMorphed:r,beforeNodeRemoved:r,afterNodeRemoved:r,beforeAttributeUpdated:r},head:{style:"merge",shouldPreserve:m=>m.getAttribute("im-preserve")==="true",shouldReAppend:m=>m.getAttribute("im-re-append")==="true",shouldRemove:r,afterHeadMorphed:r},restoreFocus:!0};function t(m,A,w={}){m=$(m);let T=g(A),M=v(m,T,w),E=n(M,()=>u(M,m,T,d=>d.morphStyle==="innerHTML"?(s(d,m,T),Array.from(m.childNodes)):i(d,m,T)));return M.pantry.remove(),E}function i(m,A,w){let T=g(A);return s(m,T,w,A,A.nextSibling),Array.from(T.childNodes)}function n(m,A){if(!m.config.restoreFocus)return A();let w=document.activeElement;if(!(w instanceof HTMLInputElement||w instanceof HTMLTextAreaElement))return A();let{id:T,selectionStart:M,selectionEnd:E}=w,d=A();return T&&T!==document.activeElement?.getAttribute("id")&&(w=m.target.querySelector(`[id="${T}"]`),w?.focus()),w&&!w.selectionEnd&&E&&w.setSelectionRange(M,E),d}let s=(function(){function m(a,l,c,p=null,_=null){l instanceof HTMLTemplateElement&&c instanceof HTMLTemplateElement&&(l=l.content,c=c.content),p||=l.firstChild;for(let y of c.childNodes){if(p&&p!=_){let C=w(a,y,p,_);if(C){C!==p&&M(a,p,C),o(C,y,a),p=C.nextSibling;continue}}if(y instanceof Element){let C=y.getAttribute("id");if(a.persistentIds.has(C)){let z=E(l,C,p,a);o(z,y,a),p=z.nextSibling;continue}}let k=A(l,y,p,a);k&&(p=k.nextSibling)}for(;p&&p!=_;){let y=p;p=p.nextSibling,T(a,y)}}function A(a,l,c,p){if(p.callbacks.beforeNodeAdded(l)===!1)return null;if(p.idMap.has(l)){let _=document.createElement(l.tagName);return a.insertBefore(_,c),o(_,l,p),p.callbacks.afterNodeAdded(_),_}else{let _=document.importNode(l,!0);return a.insertBefore(_,c),p.callbacks.afterNodeAdded(_),_}}let w=(function(){function a(p,_,y,k){let C=null,z=_.nextSibling,dt=0,H=y;for(;H&&H!=k;){if(c(H,_)){if(l(p,H,_))return H;C===null&&(p.idMap.has(H)||(C=H))}if(C===null&&z&&c(H,z)&&(dt++,z=z.nextSibling,dt>=2&&(C=void 0)),p.activeElementAndParents.includes(H))break;H=H.nextSibling}return C||null}function l(p,_,y){let k=p.idMap.get(_),C=p.idMap.get(y);if(!C||!k)return!1;for(let z of k)if(C.has(z))return!0;return!1}function c(p,_){let y=p,k=_;return y.nodeType===k.nodeType&&y.tagName===k.tagName&&(!y.getAttribute?.("id")||y.getAttribute?.("id")===k.getAttribute?.("id"))}return a})();function T(a,l){if(a.idMap.has(l))b(a.pantry,l,null);else{if(a.callbacks.beforeNodeRemoved(l)===!1)return;l.parentNode?.removeChild(l),a.callbacks.afterNodeRemoved(l)}}function M(a,l,c){let p=l;for(;p&&p!==c;){let _=p;p=p.nextSibling,T(a,_)}return p}function E(a,l,c,p){let _=p.target.getAttribute?.("id")===l&&p.target||p.target.querySelector(`[id="${l}"]`)||p.pantry.querySelector(`[id="${l}"]`);return d(_,p),b(a,_,c),_}function d(a,l){let c=a.getAttribute("id");for(;a=a.parentNode;){let p=l.idMap.get(a);p&&(p.delete(c),p.size||l.idMap.delete(a))}}function b(a,l,c){if(a.moveBefore)try{a.moveBefore(l,c)}catch{a.insertBefore(l,c)}else a.insertBefore(l,c)}return m})(),o=(function(){function m(d,b,a){return a.ignoreActive&&d===document.activeElement?null:(a.callbacks.beforeNodeMorphed(d,b)===!1||(d instanceof HTMLHeadElement&&a.head.ignore||(d instanceof HTMLHeadElement&&a.head.style!=="morph"?h(d,b,a):(A(d,b,a),E(d,a)||s(a,d,b))),a.callbacks.afterNodeMorphed(d,b)),d)}function A(d,b,a){let l=b.nodeType;if(l===1){let c=d,p=b,_=c.attributes,y=p.attributes;for(let k of y)M(k.name,c,"update",a)||c.getAttribute(k.name)!==k.value&&c.setAttribute(k.name,k.value);for(let k=_.length-1;0<=k;k--){let C=_[k];if(C&&!p.hasAttribute(C.name)){if(M(C.name,c,"remove",a))continue;c.removeAttribute(C.name)}}E(c,a)||w(c,p,a)}(l===8||l===3)&&d.nodeValue!==b.nodeValue&&(d.nodeValue=b.nodeValue)}function w(d,b,a){if(d instanceof HTMLInputElement&&b instanceof HTMLInputElement&&b.type!=="file"){let l=b.value,c=d.value;T(d,b,"checked",a),T(d,b,"disabled",a),b.hasAttribute("value")?c!==l&&(M("value",d,"update",a)||(d.setAttribute("value",l),d.value=l)):M("value",d,"remove",a)||(d.value="",d.removeAttribute("value"))}else if(d instanceof HTMLOptionElement&&b instanceof HTMLOptionElement)T(d,b,"selected",a);else if(d instanceof HTMLTextAreaElement&&b instanceof HTMLTextAreaElement){let l=b.value,c=d.value;if(M("value",d,"update",a))return;l!==c&&(d.value=l),d.firstChild&&d.firstChild.nodeValue!==l&&(d.firstChild.nodeValue=l)}}function T(d,b,a,l){let c=b[a],p=d[a];if(c!==p){let _=M(a,d,"update",l);_||(d[a]=b[a]),c?_||d.setAttribute(a,""):M(a,d,"remove",l)||d.removeAttribute(a)}}function M(d,b,a,l){return d==="value"&&l.ignoreActiveValue&&b===document.activeElement?!0:l.callbacks.beforeAttributeUpdated(d,b,a)===!1}function E(d,b){return!!b.ignoreActiveValue&&d===document.activeElement&&d!==document.body}return m})();function u(m,A,w,T){if(m.head.block){let M=A.querySelector("head"),E=w.querySelector("head");if(M&&E){let d=h(M,E,m);return Promise.all(d).then(()=>{let b=Object.assign(m,{head:{block:!1,ignore:!0}});return T(b)})}}return T(m)}function h(m,A,w){let T=[],M=[],E=[],d=[],b=new Map;for(let l of A.children)b.set(l.outerHTML,l);for(let l of m.children){let c=b.has(l.outerHTML),p=w.head.shouldReAppend(l),_=w.head.shouldPreserve(l);c||_?p?M.push(l):(b.delete(l.outerHTML),E.push(l)):w.head.style==="append"?p&&(M.push(l),d.push(l)):w.head.shouldRemove(l)!==!1&&M.push(l)}d.push(...b.values());let a=[];for(let l of d){let c=document.createRange().createContextualFragment(l.outerHTML).firstChild;if(w.callbacks.beforeNodeAdded(c)!==!1){if("href"in c&&c.href||"src"in c&&c.src){let p,_=new Promise(function(y){p=y});c.addEventListener("load",function(){p()}),a.push(_)}m.appendChild(c),w.callbacks.afterNodeAdded(c),T.push(c)}}for(let l of M)w.callbacks.beforeNodeRemoved(l)!==!1&&(m.removeChild(l),w.callbacks.afterNodeRemoved(l));return w.head.afterHeadMorphed(m,{added:T,kept:E,removed:M}),a}let v=(function(){function m(a,l,c){let{persistentIds:p,idMap:_}=d(a,l),y=A(c),k=y.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(k))throw`Do not understand how to morph style ${k}`;return{target:a,newContent:l,config:y,morphStyle:k,ignoreActive:y.ignoreActive,ignoreActiveValue:y.ignoreActiveValue,restoreFocus:y.restoreFocus,idMap:_,persistentIds:p,pantry:w(),activeElementAndParents:T(a),callbacks:y.callbacks,head:y.head}}function A(a){let l=Object.assign({},e);return Object.assign(l,a),l.callbacks=Object.assign({},e.callbacks,a.callbacks),l.head=Object.assign({},e.head,a.head),l}function w(){let a=document.createElement("div");return a.hidden=!0,document.body.insertAdjacentElement("afterend",a),a}function T(a){let l=[],c=document.activeElement;if(c?.tagName!=="BODY"&&a.contains(c))for(;c&&(l.push(c),c!==a);)c=c.parentElement;return l}function M(a){let l=Array.from(a.querySelectorAll("[id]"));return a.getAttribute?.("id")&&l.push(a),l}function E(a,l,c,p){for(let _ of p){let y=_.getAttribute("id");if(l.has(y)){let k=_;for(;k;){let C=a.get(k);if(C==null&&(C=new Set,a.set(k,C)),C.add(y),k===c)break;k=k.parentElement}}}}function d(a,l){let c=M(a),p=M(l),_=b(c,p),y=new Map;E(y,_,a,c);let k=l.__idiomorphRoot||l;return E(y,_,k,p),{persistentIds:_,idMap:y}}function b(a,l){let c=new Set,p=new Map;for(let{id:y,tagName:k}of a)p.has(y)?c.add(y):p.set(y,k);let _=new Set;for(let{id:y,tagName:k}of l)_.has(y)?c.add(y):p.get(y)===k&&_.add(y);for(let y of c)_.delete(y);return _}return m})(),{normalizeElement:$,normalizeParent:g}=(function(){let m=new WeakSet;function A(E){return E instanceof Document?E.documentElement:E}function w(E){if(E==null)return document.createElement("div");if(typeof E=="string")return w(M(E));if(m.has(E))return E;if(E instanceof Node){if(E.parentNode)return new T(E);{let d=document.createElement("div");return d.append(E),d}}else{let d=document.createElement("div");for(let b of[...E])d.append(b);return d}}class T{constructor(d){this.originalNode=d,this.realParentNode=d.parentNode,this.previousSibling=d.previousSibling,this.nextSibling=d.nextSibling}get childNodes(){let d=[],b=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;b&&b!=this.nextSibling;)d.push(b),b=b.nextSibling;return d}querySelectorAll(d){return this.childNodes.reduce((b,a)=>{if(a instanceof Element){a.matches(d)&&b.push(a);let l=a.querySelectorAll(d);for(let c=0;c<l.length;c++)b.push(l[c])}return b},[])}insertBefore(d,b){return this.realParentNode.insertBefore(d,b)}moveBefore(d,b){return this.realParentNode.moveBefore(d,b)}get __idiomorphRoot(){return this.originalNode}}function M(E){let d=new DOMParser,b=E.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(b.match(/<\/html>/)||b.match(/<\/head>/)||b.match(/<\/body>/)){let a=d.parseFromString(E,"text/html");if(b.match(/<\/html>/))return m.add(a),a;{let l=a.firstChild;return l&&m.add(l),l}}else{let l=d.parseFromString("<body><template>"+E+"</template></body>","text/html").body.querySelector("template").content;return m.add(l),l}}return{normalizeElement:A,normalizeParent:w}})();return{morph:t,defaults:e}})();function Ye(r){if(!r)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(r),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function Ct(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function Rt(r,e){if(!r)return console.debug("bino: swapContext skipped - empty html"),!1;e||(e=new DOMParser);var t=e.parseFromString(r,"text/html"),i=t.querySelector("bn-context"),n=document.querySelector("bn-context");return i?n?(ri(n,i),Mt.morph(n,i.innerHTML,{morphStyle:"innerHTML",callbacks:{beforeAttributeUpdated:function(s,o,u){if(s==="class"&&o.tagName&&o.tagName.includes("-"))return!1}}}),!0):(console.debug("bino: swapContext skipped - live DOM has no <bn-context>"),!1):(console.debug("bino: swapContext skipped - incoming HTML has no <bn-context>"),!1)}function ri(r,e){for(var t=0;t<e.attributes.length;t++){var i=e.attributes[t];i.name!=="class"&&r.getAttribute(i.name)!==i.value&&r.setAttribute(i.name,i.value)}for(var n=r.attributes.length-1;n>=0;n--){var s=r.attributes[n].name;s!=="class"&&(e.hasAttribute(s)||r.removeAttribute(s))}}function Lt(r){var e=!1;function t(){e||(e=!0,setTimeout(function(){e=!1,i()},0))}function i(){document.querySelectorAll("bn-context").forEach(n)}function n(h){var v=getComputedStyle(h),$=h.clientWidth-parseFloat(v.paddingLeft)-parseFloat(v.paddingRight);if(!($<=0)){var g=h.querySelectorAll(":scope > bn-layout-page");g.forEach(function(m){var A=m.offsetWidth,w=m.offsetHeight;if(!(A<=0)){m.style.setProperty("--bino-fit-scale",String(Math.min(1,$/A))),m.style.setProperty("--bino-fit-w",A+"px"),m.style.setProperty("--bino-fit-h",w+"px");var T=Math.min(g[0].offsetWidth/A,g[0].offsetHeight/w);m.style.setProperty("--bino-print-zoom",String(T<1?T*.99:1))}})}}var s=new ResizeObserver(t);s.observe(r);var o=new ResizeObserver(t);function u(){o.disconnect(),document.querySelectorAll("bn-context > bn-layout-page").forEach(function(h){o.observe(h)}),i()}return{rebind:u,schedule:t}}function Ge(r,e){return new Promise(function(t){var i=performance.now(),n=i,s=[];function o(){var u=performance.now(),{geometry:h,loads:v}=ni(r);(v||h.length!==s.length||h.some(function(m,A){return m!==s[A]}))&&(s=h,n=u);var $=r.querySelector("bn-layout-page"),g=u-n>=60&&(!$||$.offsetWidth>0);g||u-i>=2e3||e?.aborted?t():setTimeout(o,16)}o()})}function ni(r){var e=r.getBoundingClientRect(),t=[],i=document.fonts.status==="loading";function n(s){s.querySelectorAll("*").forEach(function(o){var u=o.getBoundingClientRect();t.push(Math.round((u.x-e.x)*100),Math.round((u.y-e.y)*100),Math.round(u.width*100),Math.round(u.height*100)),(o.complete===!1||o.componentOnReady&&!o.classList.contains("hydrated"))&&(i=!0),o.shadowRoot&&n(o.shadowRoot)})}return n(r),{geometry:t,loads:i}}function D(r){return r.type==="number_range"?[r.name,r.name+"_max"]:[r.name]}function W(r,e){var t=new URLSearchParams(r),i=new URLSearchParams;return e.forEach(function(n){t.getAll(n).forEach(function(s){i.append(n,s)})}),i.toString()}function me(r,e,t){var i=new URLSearchParams(e);return Object.entries(t).forEach(function([n,s]){i.delete(n),(s||[]).forEach(function(o){i.append(n,o)})}),W(i,r)}function Ot(r){return(r.multiple?r.defaults||[]:[r.default??""]).filter(Boolean)}function ee(r,e){var t=new URLSearchParams(e).getAll(r.name);r.multiple||(t=t.slice(0,1));var i=t.filter(Boolean);return!i.length&&!(t.length&&r.allowEmpty)&&(i=Ot(r)),[...new Set(i)]}function se(r,e){return new URLSearchParams(e).get(r.name+"_max")||""}function Oe(r,e){return r.required&&!ee(r,e).length}function ge(r){return r.type==="number_range"&&r.options?.min!==void 0&&r.options?.max!==void 0}function Be(r,e,t){var{min:i,max:n}=r.options,s=function(o,u){var h=parseFloat(o);return isNaN(h)?u:Math.min(Math.max(h,i),n)};return[s(e,i),s(t,n)]}function qe(r,e,t){var i=(r.options?.items||[]).filter(function(s){return s.value||!r.multiple}),n=e.filter(function(s){return!i.some(function(o){return o.value===s})});return n.map(function(s){return{value:s,label:s+(r.optionsFailed?"":" ("+t.notListed+")")}}).concat(i.map(function(s){return{value:s.value,label:s.label||s.value}}))}function be(r){return r.label||r.name}function ne(r,e,t,i){var n=[e[0]||"",t];if(ge(r)&&(n=Be(r,...n).map(String)),r.type==="number_range"){var[s,o]=n.map(i.number);return!s&&!o?i.empty:o?s?s+" "+i.to+" "+o:i.to+" "+o:i.from+" "+s}if(r.type==="select"){var u=qe(r,e,i);return e.length?e.map(function(v){return u.find(function($){return $.value===v}).label}).join(", "):u.find(function(v){return!v.value})?.label||i.none}if(!e.length)return i.empty;if(r.type==="number")return i.number(e[0]);var h=r.type==="date"?new Date(e[0]+"T00:00"):r.type==="date_time"?new Date(e[0]):NaN;return isNaN(h)||new Date(e[0].slice(0,10)).getUTCDate()!==Number(e[0].slice(8,10))?e[0]:h.toLocaleString(i.locale,r.type==="date"?{dateStyle:"medium"}:{dateStyle:"medium",timeStyle:"short"})}function si(r,e){var[t,i]=[e,""].map(function(n){var s=ee(r,n);if(r.type!=="number_range")return s.sort();var o=[s[0]||"",se(r,n)];return ge(r)?Be(r,...o):o});return t.join(`
`)===i.join(`
`)}var Pt=3;function Bt(r,e,t,i){return r.filter(function(n){return!t[n.name]&&!si(n,e)}).flatMap(function(n){var s=ee(n,e),o=be(n)+": ",u=Object.fromEntries(D(n).map(function($){return[$,null]})),h=!n.required;if(n.type!=="select"||!s.length||s.length>Pt){var v=o+(s.length>Pt?i.chosen(s.length):ne(n,s,se(n,e),i));return[{param:n.name,text:v,name:v,changes:h?u:null}]}return n.multiple&&n.allowEmpty&&Ot(n).length&&(u={[n.name]:[""]}),s.map(function($){var g=ne(n,[$],"",i),m=s.filter(function(A){return A!==$});return{param:n.name,text:g,name:o+g,changes:m.length?{[n.name]:m}:h?u:null}})})}function qt(r,e){var t=r.filter(function(i){return!i.required&&!e[i.name]}).flatMap(D);return Object.fromEntries(t.map(function(i){return[i,null]}))}function K(r){return F`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${r}</svg>`}var B={sidebar:K(F`<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M9 4.5v15"/>`),menu:K(F`<path d="M4 6.5h16M4 12h16M4 17.5h16"/>`),close:K(F`<path d="M6 6l12 12M18 6L6 18"/>`),filter:K(F`<path d="M4 5h16l-6.2 7.4V19l-3.6-2v-4.6z"/>`),lock:K(F`<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`),down:K(F`<path d="M6 9.5l6 6 6-6"/>`),check:K(F`<path d="M5 12.5l4.5 4.5L19 7.5"/>`),less:K(F`<path d="M5.5 12h13"/>`),more:K(F`<path d="M5.5 12h13M12 5.5v13"/>`)};var oi={locale:"en-GB",number:function(r){return r},sidebar:"Menu and filters",fold:"Fold the sidebar",unfold:"Open the sidebar",openSheet:"Open menu and filters",close:"Close",menu:"Pages",filters:"Filters",openFilters:function(r){return"Open the filters"+(r?", "+r+" active":"")},readAt:"Data read on",chosen:function(r){return r+" chosen"},none:"No selection",empty:"empty",choose:"Please choose",notListed:"not in the list",optionsFailed:"Options could not be loaded.",badValue:"Enter a valid value.",chooseValue:"Choose a value.",chooseRange:"Choose a range.",fullRange:"Use the full range",required:"required",locked:"cannot be changed here",search:"Search",nothingFound:"Nothing found",from:"from",to:"to",minimum:"minimum",maximum:"maximum",less:"less",more:"more",activeFilters:"Active filters",remove:function(r){return"Remove "+r},reset:"Reset",resetAll:"Reset all filters",loading:function(r){return"Loading "+(r||"the page")+"."},late:"This takes longer than usual.",cancel:"Cancel",missingTitle:"Required parameters missing",refusedTitle:function(r){return r===1?"This value cannot be used":"These values cannot be used"},refused:function(r,e){return r+': "'+e+'" is not allowed.'},fillIn:["Please fill in the required fields marked with","to view the report."],notFoundTitle:"Page not found",notFound:"There is no page at this address.",chooseInMenu:"Choose a page in the menu.",failedTitle:"This page could not be loaded",failed:"Something went wrong on the server.",tryLater:"Try again later.",errorID:function(r){return"Error ID: "+r+". Please add it when you report this problem."},loadFailedTitle:"The page could not be loaded",notChanged:"The page below has not changed.",tryAgain:"Try again, or reload this page.",noAnswer:"The server did not answer.",tooMany:"Too many requests.",tryIn:function(r){return"Try again in "+r+(r==="1"?" second.":" seconds.")},noReportPage:"The answer is no page of this report.",status:function(r){return"The server answered with HTTP "+r+"."}},ai={locale:"de-DE",number:function(r){return r.replace(".",",")},sidebar:"Men\xFC und Filter",fold:"Seitenleiste einklappen",unfold:"Seitenleiste \xF6ffnen",openSheet:"Men\xFC und Filter \xF6ffnen",close:"Schlie\xDFen",menu:"Seiten",filters:"Filter",openFilters:function(r){return"Filter \xF6ffnen"+(r?", "+r+" aktiv":"")},readAt:"Daten gelesen am",chosen:function(r){return r+" gew\xE4hlt"},none:"Keine Auswahl",empty:"leer",choose:"Bitte w\xE4hlen",notListed:"nicht in der Liste",optionsFailed:"Die Optionen konnten nicht geladen werden.",badValue:"Bitte einen g\xFCltigen Wert eingeben.",chooseValue:"Bitte einen Wert w\xE4hlen.",chooseRange:"Bitte einen Bereich w\xE4hlen.",fullRange:"Ganzen Bereich \xFCbernehmen",required:"Pflichtfeld",locked:"hier nicht \xE4nderbar",search:"Suchen",nothingFound:"Nichts gefunden",from:"ab",to:"bis",minimum:"Minimum",maximum:"Maximum",less:"weniger",more:"mehr",activeFilters:"Aktive Filter",remove:function(r){return r+" entfernen"},reset:"Zur\xFCcksetzen",resetAll:"Alle Filter zur\xFCcksetzen",loading:function(r){return"L\xE4dt "+(r||"die Seite")+"."},late:"Das dauert l\xE4nger als sonst.",cancel:"Abbrechen",missingTitle:"Es fehlen Angaben",refusedTitle:function(r){return r===1?"Dieser Wert ist nicht m\xF6glich":"Diese Werte sind nicht m\xF6glich"},refused:function(r,e){return r+": \u201E"+e+"\u201C ist nicht erlaubt."},fillIn:["Bitte die Felder mit","ausf\xFCllen, um den Bericht zu sehen."],notFoundTitle:"Seite nicht gefunden",notFound:"Unter dieser Adresse gibt es keine Seite.",chooseInMenu:"Bitte eine Seite im Men\xFC w\xE4hlen.",failedTitle:"Diese Seite konnte nicht geladen werden",failed:"Auf dem Server ist ein Fehler aufgetreten.",tryLater:"Bitte sp\xE4ter noch einmal versuchen.",errorID:function(r){return"Fehler-ID: "+r+". Bitte bei einer Meldung mit angeben."},loadFailedTitle:"Die Seite konnte nicht geladen werden",notChanged:"Die Seite darunter ist unver\xE4ndert.",tryAgain:"Bitte noch einmal versuchen oder diese Seite neu laden.",noAnswer:"Der Server hat nicht geantwortet.",tooMany:"Zu viele Anfragen.",tryIn:function(r){return"Bitte in "+r+(r==="1"?" Sekunde":" Sekunden")+" noch einmal versuchen."},noReportPage:"Die Antwort ist keine Seite dieses Berichts.",status:function(r){return"Der Server hat mit HTTP "+r+" geantwortet."}};function Xe(r){return r==="de"?ai:oi}var q=L`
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
`;var Ze=class extends R{static properties={chips:{type:Array},texts:{type:Object}};static styles=[q,L`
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
  `];render(){return this.chips.length?f`
      <ul aria-label=${this.texts.activeFilters} @wheel=${this._onWheel}>
        ${this.chips.map(e=>f`
          <li><span title=${e.text}>${e.text}</span>${e.changes?f`
            <button type="button" aria-label=${this.texts.remove(e.name)} @click=${()=>this._onRemove(e)}>${B.close}</button>`:""}
          </li>`)}
      </ul>
      ${this.chips.some(e=>e.changes)?f`
        <button type="button" class="link" @click=${this._onReset}>${this.texts.reset}</button>`:""}
    `:""}willUpdate(){this._hadFocus=!!this.renderRoot.activeElement}updated(){this._hadFocus&&!this.renderRoot.activeElement&&[...this.renderRoot.querySelectorAll("li button")].at(-1)?.focus()}_onWheel(e){var t=e.currentTarget,i=t.scrollLeft;t.scrollLeft+=e.deltaY,t.scrollLeft!==i&&e.preventDefault()}_onRemove(e){this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e.changes,wait:0},bubbles:!0,composed:!0}))}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-chips",Ze);var{I:ir}=kt;var Ut=r=>r.strings===void 0;var li={},Ht=(r,e=li)=>r._$AH=e;var oe=ie(class extends Q{constructor(r){if(super(r),r.type!==I.PROPERTY&&r.type!==I.ATTRIBUTE&&r.type!==I.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!Ut(r))throw Error("`live` bindings can only contain a single expression")}render(r){return r}update(r,[e]){if(e===O||e===S)return e;let t=r.element,i=r.name;if(r.type===I.PROPERTY){if(e===t[i])return O}else if(r.type===I.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(i))return O}else if(r.type===I.ATTRIBUTE&&t.getAttribute(i)===e+"")return O;return Ht(r),e}});var Ft=L`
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
`,Je=class extends R{static properties={buttonId:{type:String},label:{type:String},required:{type:Boolean},text:{type:String},items:{type:Array},values:{type:Array},multiple:{type:Boolean},describedBy:{type:String},texts:{type:Object},_open:{state:!0},_search:{state:!0},_place:{state:!0}};constructor(){super(),this._open=!1,this._search="",this._place={},this._placePopup=this._placePopup.bind(this),this._onPointerdown=this._onPointerdown.bind(this)}createRenderRoot(){return this}disconnectedCallback(){super.disconnectedCallback(),this.close()}render(){return f`
      <button type="button" class="picker" id=${this.buttonId} aria-haspopup="dialog" aria-expanded=${this._open?"true":"false"}
        aria-describedby=${this.describedBy||S} @click=${this._onToggle} @keydown=${this._onKeydown}>
        <span>${this.label}${this.required?f`<i class="required" aria-hidden="true">*</i><i class="hidden-text"> (${this.texts.required})</i>`:""}: <b>${this.text}</b></span>${B.down}
      </button>
      ${this._open?this._renderPopup():""}
    `}_found(){var e=this._search.trim().toLocaleLowerCase();return this.items.filter(function(t){return t.label.toLocaleLowerCase().includes(e)})}_renderPopup(){var e=this._found();return f`
      <div class="popup" role="dialog" aria-label=${this.label} tabindex="-1" style=${re(this._place)}
        @keydown=${this._onKeydown} @focusout=${this._onFocusout}>
        <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
          .value=${oe(this._search)} @input=${t=>{this._search=t.target.value}}>
        <ul>${e.map(t=>f`<li>${this._renderItem(t,this.values.includes(t.value))}</li>`)}</ul>
        ${e.length?"":f`<p role="status">${this.texts.nothingFound}</p>`}
      </div>`}_renderItem(e,t){return this.multiple?f`<label><input type="checkbox" value=${e.value} .checked=${oe(t)} @change=${()=>this._pick(e)}><span>${e.label}</span></label>`:f`<button type="button" value=${e.value} aria-pressed=${t?"true":"false"} @click=${()=>this._pick(e)}>
      <span>${e.label}</span>${t?B.check:""}</button>`}_pick(e){this.dispatchEvent(new CustomEvent("pick",{detail:e.value})),this.multiple||this.close(!0)}async _onToggle(){if(this._open){this.close(!0);return}this._search="",this._placePopup(),this._open=!0,window.addEventListener("resize",this._placePopup),window.addEventListener("scroll",this._placePopup,!0),document.addEventListener("pointerdown",this._onPointerdown,!0),await this.updateComplete,this.querySelector(window.matchMedia("(pointer: coarse)").matches?".popup":".popup input")?.focus()}close(e){this._open&&(this._open=!1,window.removeEventListener("resize",this._placePopup),window.removeEventListener("scroll",this._placePopup,!0),document.removeEventListener("pointerdown",this._onPointerdown,!0),e&&this.querySelector(".picker").focus())}_placePopup(){var e=this.querySelector(".picker").getBoundingClientRect(),t=6,i=window.innerHeight-e.bottom-2*t,n=e.top-2*t,s=i>=Math.min(300,n),o=Math.max(e.width,240);this._place={width:o+"px",left:Math.max(t,Math.min(e.left,window.innerWidth-o-t))+"px",maxHeight:Math.min(s?i:n,360)+"px",top:s?e.bottom+t+"px":"auto",bottom:s?"auto":window.innerHeight-e.top+t+"px",transformOrigin:s?"50% 0":"50% 100%"}}_onPointerdown(e){e.composedPath().includes(this)||this.close()}_onFocusout(e){e.relatedTarget&&!this.contains(e.relatedTarget)&&this.close()}_onKeydown(e){if(this._open)if(e.key==="Escape")e.stopPropagation(),this.close(!0);else if(e.key==="ArrowDown"||e.key==="ArrowUp"){e.preventDefault();var t=Array.from(this.querySelectorAll(".popup input, .popup li button")),i=t.indexOf(e.target);t[Math.max(0,Math.min(i+(e.key==="ArrowDown"?1:-1),t.length-1))].focus()}else e.key==="Enter"&&e.target.type==="search"&&this._search.trim()&&this._found().length&&(e.preventDefault(),this._pick(this._found()[0]))}};customElements.define("bino-picker",Je);var di=6,hi=20,It=document.createElement("canvas").getContext("2d"),et=class extends R{static properties={param:{type:Object},state:{type:Object},epoch:{type:Number},texts:{type:Object},_halfTyped:{state:!0}};static styles=[q,Ft,L`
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
  `];constructor(){super(),this._typed=new Map,this._halfTyped=!1}willUpdate(e){e.has("epoch")&&(this._typed.clear(),this._halfTyped=!1,this.renderRoot.querySelectorAll("input").forEach(function(t){t.validity.badInput&&(t.value="")}),this.renderRoot.querySelector("bino-picker")?.close())}render(){var{param:e,state:t,texts:i}=this,n="param-"+e.name,s=this._typed.size>0,o=this._halfTyped?i.badValue:s?"":t.refused?t.refused.reason:t.missing?e.type==="select"?i.chooseValue:ge(e)?i.chooseRange:i.badValue:"",u=[e.description?n+"-desc":"",e.optionsFailed?n+"-options":"",o?n+"-error":""].filter(Boolean).join(" ")||S,h={id:n,label:be(e),describedBy:u,invalid:!!o};return f`
      ${t.fixed?this._renderLocked(h):this._renderControl(h)}
      ${e.optionsFailed?f`<p class="note error" id="${n}-options">${i.optionsFailed}</p>`:""}
      ${o?f`<p class="note error" id="${n}-error">${o}</p>`:""}
    `}_renderLabel({id:e,label:t},i,n){var s=f`${t}${this.param.required&&!this.state.fixed?f`<span class="required" aria-hidden="true">*</span>`:""}${this.param.required&&!this.state.fixed&&this.param.type==="select"?f`<span class="hidden-text"> (${this.texts.required})</span>`:""}`;return f`
      <div class="label">
        ${n?f`<label for=${n}>${s}</label>`:f`<span id="${e}-label">${s}</span>`}
        ${i?f`<span class="side">${i}</span>`:""}
      </div>
      ${this._renderDescription(e)}`}_renderDescription(e){return this.param.description?f`<p class="note" id="${e}-desc">${this.param.description}</p>`:""}_renderLocked(e){var{param:t,state:i,texts:n}=this;return f`
      ${this._renderLabel(e)}
      <p class="locked" id=${e.id}>${B.lock}<span>${ne(t,i.values,i.max,n)} (${n.locked})</span></p>`}_renderControl(e){var{param:t,state:i}=this,n=t.options||{};switch(t.type){case"select":return this._renderSelect(e);case"number_range":return ge(t)?this._renderSliders(e):this._renderRange(e,n);case"number":return f`
          ${this._renderLabel(e,"",e.id)}
          <div class="fields">
            ${this._renderStep(e,-1,n.min)}
            ${this._renderField(e,"number",t.name,i.values[0],n)}
            ${this._renderStep(e,1,n.max)}
          </div>`;default:{var s=t.type==="date"?"date":t.type==="date_time"?"datetime-local":"text";return f`
          ${this._renderLabel(e,"",e.id)}
          ${this._renderField(e,s,t.name,i.values[0],n)}`}}}_renderField(e,t,i,n,s){return f`<input type=${t} class="field" id=${e.id} name=${i} aria-label=${e.name||S}
      .value=${oe(this._typed.get(i)??(n||""))}
      placeholder=${this.param.default??""} min=${s.min??S} max=${s.max??S} step=${s.step??S}
      aria-required=${this.param.required&&i===this.param.name?"true":S} aria-invalid=${e.invalid?"true":"false"}
      aria-describedby=${e.describedBy} autocomplete="off"
      @input=${this._onType} @change=${o=>this._send(o.target,!1)} @blur=${o=>this._send(o.target,!0)} @keydown=${this._onKeydown}>`}_renderStep({label:e},t,i){var{param:n,state:s,texts:o}=this,u=parseFloat(this._typed.get(n.name)??s.values[0]);return f`<button type="button" class="icon-button" tabindex="-1" aria-label="${e}: ${t<0?o.less:o.more}"
      aria-disabled=${i!==void 0&&u*t>=i*t?"true":"false"} @click=${()=>this._onStep(t)}>
      ${t<0?B.less:B.more}</button>`}_renderRange(e,t){var{param:i,state:n,texts:s}=this,o=e.invalid&&!!n.refused&&n.refused.value!==n.values[0],u=e.invalid&&!(o&&n.refused.value===n.max),h=(v,$,g)=>({...e,id:v,name:e.label+" "+$,invalid:g});return f`
      ${this._renderLabel(e,"",e.id)}
      <div class="fields">
        ${this._renderField(h(e.id,s.minimum,u),"number",i.name,n.values[0],t)}
        <span>${s.to}</span>
        ${this._renderField(h(e.id+"-max",s.maximum,o),"number",i.name+"_max",n.max,t)}
      </div>`}_renderSliders(e){var{param:t,state:i,texts:n}=this,{min:s,max:o,step:u}=t.options,[h,v]=Be(t,this._typed.get(t.name)??i.values[0],this._typed.get(t.name+"_max")??i.max),$=m=>o>s?(m-s)/(o-s)*100:0,g=(m,A,w,T,M)=>f`
      <input type="range" id=${m} name=${A} class=${M?"above":""} aria-label="${e.label} ${T}"
        min=${s} max=${o} step=${u??1} .value=${oe(String(w))}
        aria-describedby=${e.describedBy} @input=${this._onSlide} @change=${this._onSlid}>`;return f`
      ${this._renderLabel(e,n.number(String(h))+" "+n.to+" "+n.number(String(v)),e.id)}
      <div class="sliders" style="--from: ${$(h)}%; --rest: ${100-$(v)}%">
        ${g(e.id,t.name,h,n.minimum,$(h)>50)}
        ${g(e.id+"-max",t.name+"_max",v,n.maximum,!1)}
      </div>
      ${i.missing&&!this._typed.size?f`
        <button type="button" class="link" @click=${this._onFullRange}>${n.fullRange}</button>`:""}`}_renderSelect(e){var{param:t,state:i,texts:n}=this,s=qe(t,i.values,n),o=!i.values.length,u=t.required&&!t.multiple?n.choose:ne(t,[],"",n),h=g=>o?g.value==="":i.values.includes(g.value);if(s.length<=di&&s.every(g=>g.label.length<=hi)){var v=!t.multiple&&s.length>1&&s.length*(this._widthOf(s)+16)<=232,$=s.findIndex(h);return f`
        ${this._renderLabel(e,o&&$<0?u:t.multiple?n.chosen(i.values.length):"")}
        <div id=${e.id} class=${v?"segments":"pills"} role="group" aria-labelledby="${e.id}-label" aria-describedby=${e.describedBy}
          style="--count: ${s.length}; --at: ${$}">
          ${v&&$>=0?f`<span class="marker"></span>`:""}
          ${s.map(g=>f`<button type="button" value=${g.value} aria-pressed=${h(g)?"true":"false"}
            @click=${()=>this._onPick(g.value,!0)}>${g.label}</button>`)}
        </div>`}return this._canBeNone()&&!t.multiple&&!s.some(g=>g.value==="")&&s.unshift({value:"",label:n.none}),f`
      ${this._renderDescription(e.id)}
      <bino-picker .buttonId=${e.id} .label=${e.label} .required=${!!t.required}
        .text=${o?u:t.multiple?String(i.values.length):ne(t,i.values,"",n)}
        .items=${s} .values=${o?[""]:i.values} .multiple=${!!t.multiple} .describedBy=${e.describedBy===S?"":e.describedBy}
        .texts=${n} @pick=${g=>this._onPick(g.detail)}></bino-picker>`}_widthOf(e){var{fontSize:t,fontFamily:i}=getComputedStyle(this);return It.font="600 "+t+" "+i,Math.max(...e.map(n=>It.measureText(n.label).width))}_canBeNone(){return!this.param.required&&!this.param.default}_onPick(e,t){var{param:i,state:n,texts:s}=this,o=n.values.filter(v=>v!==e),u=o.length<n.values.length,h;if(i.multiple)h=qe(i,u?o:o.concat(e),s).map(v=>v.value).filter(v=>v===e?!u:o.includes(v));else{if(u&&!(t&&this._canBeNone()))return;h=u||!e?[]:[e]}!h.length&&i.allowEmpty&&(i.multiple||i.default)&&(h=[""]),this._change({[i.name]:h},i.multiple?400:0)}_onType(e){this._typed.set(e.target.name,e.target.value),this._halfTyped=!1,this.requestUpdate()}_onKeydown(e){e.key==="Enter"&&!e.isComposing&&this._send(e.target,!0)}_send(e,t){var{name:i,value:n,type:s,validity:o}=e;if(!(!this._typed.has(i)&&!o.badInput)){if(o.badInput){this._halfTyped=t;return}if(!(!t&&s.startsWith("date")&&n&&n<"1000")){this._typed.delete(i),this.requestUpdate(),n=n.trim();var u=(i===this.param.name?this.state.values[0]:this.state.max)||"";n!==u&&this._change({[i]:n?[n]:null},0)}}}_onStep(e){var t=this.renderRoot.getElementById("param-"+this.param.name);e<0?t.stepDown():t.stepUp(),this._typed.set(t.name,t.value),this._send(t,!0)}_onSlide(e){var[t,i]=this.renderRoot.querySelectorAll(".sliders input");parseFloat(t.value)>parseFloat(i.value)&&(e.target===t?t.value=i.value:i.value=t.value),this._typed.set(t.name,t.value),this._typed.set(i.name,i.value),this.requestUpdate()}_onFullRange(){this._onSlide({}),this.renderRoot.querySelector(".sliders input").focus(),this._onSlid()}_onSlid(){var e=Object.fromEntries(Array.from(this._typed,([t,i])=>[t,[i]]));this._typed.clear(),this._change(e,0)}_change(e,t){var{param:i,state:n}=this,s=me(D(i),"",e);this.state={...n,values:i.name in e?ee(i,s):n.values,max:i.name+"_max"in e?se(i,s):n.max,refused:null},this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e,wait:t},bubbles:!0,composed:!0}))}};customElements.define("bino-filter",et);var tt=class extends R{static properties={params:{type:Array},query:{type:String},pageQuery:{type:String},invalid:{type:Array},fixed:{type:Object},canReset:{type:Boolean},epoch:{type:Number},texts:{type:Object}};static styles=[q,L`
    :host {
      display: block;
    }
    bino-filter + bino-filter {
      margin-top: 16px;
    }
    .link {
      margin-top: 10px;
    }
  `];render(){return f`
      <div role="group" aria-label=${this.texts.filters}>
        ${this.params.map(e=>f`
          <bino-filter .param=${e} .state=${this._stateOf(e)} .epoch=${this.epoch} .texts=${this.texts}></bino-filter>`)}
      </div>
      ${this.canReset?f`<button type="button" class="link" @click=${this._onReset}>${this.texts.resetAll}</button>`:""}
    `}_stateOf(e){var t=this.fixed[e.name];if(t)return{fixed:!0,values:t.filter(Boolean),max:this.fixed[e.name+"_max"]?.[0]||""};var i=W(this.query,D(e))===W(this.pageQuery,D(e));return{values:ee(e,this.query),max:se(e,this.query),missing:Oe(e,this.query),refused:i&&this.invalid.find(n=>n.name===e.name)}}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-filters",tt);var ve=class extends Q{constructor(e){if(super(e),this.it=S,e.type!==I.CHILD)throw Error(this.constructor.directiveName+"() can only be used in child bindings")}render(e){if(e===S||e==null)return this._t=void 0,this.it=e;if(e===O)return e;if(typeof e!="string")throw Error(this.constructor.directiveName+"() called with a non-string value");if(e===this.it)return this._t;this.it=e;let t=[e];return t.raw=t,this._t={_$litType$:this.constructor.resultType,strings:t,values:[]}}};ve.directiveName="unsafeHTML",ve.resultType=1;var Nt=ie(ve);var it=class extends R{static properties={markup:{type:String}};static styles=[q,L`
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
  `];render(){return Nt(this.markup||"")}updated(){this.getAttribute("place")==="header"&&this.renderRoot.querySelectorAll("p").forEach(function(e){if(!(e.childNodes.length<2||!e.firstChild.matches?.("img, a:has(> img)"))){var t=document.createElement("span");t.append(...[...e.childNodes].slice(1)),e.append(t),e.classList.add("logo")}}),this.renderRoot.querySelectorAll("a[href]").forEach(function(e){var t=document.createElement("a");t.href=e.getAttribute("href"),!(!t.protocol.startsWith("http")||t.origin===window.location.origin)&&(e.setAttribute("target","_blank"),e.setAttribute("rel",((e.getAttribute("rel")||"")+" noopener").trim()))})}};customElements.define("bino-markup",it);function ui(r){var e=r.split(/[^\p{L}\p{N}]+/u).filter(Boolean);return e.length>1?e[0][0]+e[1][0]:(e[0]||r).slice(0,2)}function pi(r){var e=[];return r.forEach(function(t){var i=e.at(-1);i&&i.title===t.group?i.entries.push(t):e.push({title:t.group,entries:[t]})}),e}var rt=class extends R{static properties={entries:{type:Array},current:{type:Object},loading:{type:Boolean},query:{type:String},folded:{type:Boolean,reflect:!0},texts:{type:Object},_tip:{state:!0}};static styles=[q,L`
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
  `];constructor(){super(),this.entries=[],this._tip=null,this._resize=new ResizeObserver(this._placeMarker.bind(this))}render(){return f`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${pi(this.entries).map(e=>f`
          <div class="group">
            ${e.title?f`<h2>${e.title}</h2>`:""}
            <ul>${e.entries.map(t=>this._renderEntry(t))}</ul>
          </div>`)}
      </nav>
      ${this.folded&&this._tip?f`<span id="tip" aria-hidden="true" style=${re(this._tip.place)}>${this._tip.title}</span>`:""}
    `}_renderEntry(e){var t=e===this.current,i=t&&this.loading,n=W(this.query,e.params||[]),s=u=>this._showTip(u.currentTarget,e.title),o=()=>{this._tip=null};return f`
      <li>
        <a href=${e.path+(n?"?"+n:"")} aria-current=${t?"page":S} aria-busy=${i?"true":S}
          @pointerenter=${s} @pointerleave=${o} @focus=${s} @blur=${o}>
          <span class="initials" aria-hidden="true">${ui(e.title)}</span>
          <span class="title ${this.folded?"hidden-text":""}">${e.title}</span>
          ${i?f`<span class="spinner"></span>`:""}
        </a>
      </li>`}firstUpdated(){this._resize.observe(this.renderRoot.querySelector("nav"))}updated(){this._placeMarker()}_placeMarker(){var e=this.renderRoot.getElementById("marker"),t=this.renderRoot.querySelector("a[aria-current]");e.hidden=!t||!t.offsetHeight,!e.hidden&&(e.style.left=t.offsetLeft+"px",e.style.top=t.offsetTop+"px",e.style.width=t.offsetWidth+"px",e.style.height=t.offsetHeight+"px",e.offsetTop,e.classList.add("placed"))}_showTip(e,t){var i=e.getBoundingClientRect();this._tip={title:t,place:{left:i.right+16+"px",top:i.top+i.height/2+"px"}}}_onKeydown(e){e.key==="Escape"&&(this._tip=null)}};customElements.define("bino-menu",rt);var nt=class extends R{static properties={text:{type:String},late:{type:Boolean},texts:{type:Object}};static styles=[q,L`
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
  `];render(){return f`
      ${this.text?f`<span class="spinner"></span>`:""}
      <p role="status" aria-live="polite">${this.text}${this.late?" "+this.texts.late:""}</p>
      ${this.late?f`<button type="button" @click=${this._onCancel}>${this.texts.cancel}</button>`:""}
    `}_onCancel(){this.dispatchEvent(new CustomEvent("bino-cancel",{bubbles:!0,composed:!0}))}};customElements.define("bino-status",nt);var P=window.__binoServeConfig||{},at=P.menu||[],N=P.queryParams||[],Ue=P.missingParams||[],ae=P.invalidParams||[],_e=P.fixedParams||{},U=P.currentPath||"/",Dt=P.currentURL||"/",ye=P.readAt,He=P.initialContextBase64||"",x=Xe(document.documentElement.lang),zt="bino-serve-folded";function xe(){return window.location.pathname+window.location.search}function we(r){return new URL(r,window.location.origin).pathname}function le(r){return at.find(function(e){return we(e.path)===we(r)})}function st(r,e){return e?r+"?"+e:r}function ci(){for(var r=document.activeElement;r?.shadowRoot?.activeElement;)r=r.shadowRoot.activeElement;return r}function fi(r){var e=document.createElement("p");return e.textContent=r,e.outerHTML}function mi(){try{return!!window.localStorage.getItem(zt)}catch{return!1}}function ot(r){return new Promise(function(e){setTimeout(e,r)})}function $e(r,e,t){return Object.assign(new Error(r),{help:e,id:t})}async function jt(r,e){try{var t=await fetch(r,{headers:{"X-Requested-With":"bino-serve"},signal:e});return{response:t,text:await t.text()}}catch{throw $e(x.noAnswer)}}async function gi(r,e){await Promise.all(Array.from(r.querySelectorAll("bn-dataset[src], bn-datasource[src]"),async function(t){var i=await jt(t.getAttribute("src"),e);i.response.ok&&(t.textContent=i.text,t.removeAttribute("src"))}))}var lt=class extends R{static properties={narrow:{type:Boolean,reflect:!0},folded:{type:Boolean,reflect:!0},sheetOpen:{type:Boolean,reflect:!0,attribute:"sheet-open"},chromeless:{type:Boolean,reflect:!0},_path:{state:!0},_query:{state:!0},_epoch:{state:!0},_loading:{state:!0},_busy:{state:!0},_covered:{state:!0},_loadingText:{state:!0},_late:{state:!0}};static styles=[q,L`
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
  `];constructor(){super(),this._mq=window.matchMedia("(min-width: 1024px)"),this._syncMode(),this.chromeless=!1,this._path=U,this._query=window.location.search,this._epoch=0,this._loading=!1,this._busy=!1,this._covered=!1,this._emptyPage={},this._loadingText="",this._late=!1,this._timers=[],this._load=null,this._next=null}render(){var e=le(this._path),t=Bt(N,this._query,_e,x),i=t.some(function(o){return o.changes}),n=new Set(t.map(function(o){return o.param})).size,s=this.narrow&&this.sheetOpen;return f`
      <aside id="side" aria-label=${x.sidebar} role=${this.narrow?"dialog":S} aria-modal=${this.narrow?"true":S}
        ?inert=${this.narrow&&!this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${P.shell?.header||fi(P.shell?.title||"")}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded?"false":"true"} title=${this.folded?x.unfold:x.fold}
            aria-label=${this.folded?x.unfold:x.fold} @click=${()=>this._setFolded(!this.folded)}>${B.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${x.close} @click=${this._closeSheet}>${B.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${at} .current=${e} .loading=${this._loading&&e!==le(U)} .query=${this._query}
            .folded=${this.folded} .texts=${x}></bino-menu>
          <bino-filters ?hidden=${this.folded||!N.length} .params=${N} .query=${this._query}
            .pageQuery=${new URL(this._shownURL||Dt,window.location.origin).search} .invalid=${ae} .fixed=${_e}
            .canReset=${i} .epoch=${this._epoch} .texts=${x}></bino-filters>
          <div id="open-filters" ?hidden=${!this.folded||!N.length}>
            <button type="button" class="icon-button" title=${x.openFilters(0)} aria-label=${x.openFilters(n)}
              @click=${this._openFilters}>${B.filter}${n?f`<span class="count">${n}</span>`:""}</button>
          </div>
          <p id="read-at" ?hidden=${this.folded||!ye}>${ye?f`${x.readAt} <time datetime=${ye}>${new Date(ye).toLocaleString(x.locale,{dateStyle:"medium",timeStyle:"short"})}</time>`:""}</p>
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
        <div id="frame" class=${this._covered?"shown":""} aria-hidden="true"><div style=${re(this._emptyPage)}></div></div>
        ${this._busy?f`<div id="progress" aria-hidden="true"></div>`:""}
      </main>
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${x}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `}firstUpdated(){this._outlet=this.renderRoot.getElementById("outlet"),this._fit=Lt(this._outlet),this._pageIsShown(),this._mq.addEventListener("change",this._syncMode.bind(this)),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-change",this._onChange.bind(this)),this.addEventListener("bino-reset",this._onReset.bind(this)),this.addEventListener("bino-cancel",this._cancelLoad.bind(this)),this._initContent()}_pageIsShown(){this._shownURL=xe(),this._shownEntry=history.state,this._path=U,this._query=window.location.search,this._loading=!1,this.chromeless=!at.length&&!N.length,this.requestUpdate()}_syncMode(){this.narrow=!this._mq.matches,this.sheetOpen=!1,this.folded=!this.narrow&&mi()}_setFolded(e){this.folded=e;try{window.localStorage.setItem(zt,e?"1":"")}catch{}}async _openFilters(){this._setFolded(!1),await this.updateComplete,this.renderRoot.getElementById("fold").focus()}async _openSheet(){this.sheetOpen=!0,await this.updateComplete,this.renderRoot.getElementById("close").focus()}async _closeSheet(){this.sheetOpen&&(this.sheetOpen=!1,await this.updateComplete,this.renderRoot.getElementById("open-sheet").focus())}_onKeydown(e){e.key==="Escape"&&this._closeSheet()}_initContent(){if(this._started=Ct(),P.error){this._showPageError(P.error);return}if(Ue&&Ue.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}this._started=this._started.then(this._injectInitialContent.bind(this))}_injectInitialContent(){if(He){var e=Ye(He),t=new DOMParser;Rt(e,t),He=null,this._fit.rebind()}}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),Pe(f`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){this.querySelectorAll("bn-context").forEach(function(e){e.remove()}),this._removeBanners()}_showMissingParamsMessage(){this._clearPage(),this._addBanner(f`
      <strong>${ae.length?x.refusedTitle(ae.length):x.missingTitle}</strong>
      ${ae.map(function(e){var t=N.find(function(i){return i.name===e.name});return f`<p>${x.refused(be(t),e.value)} ${e.reason}</p>`})}
      ${Ue.length>ae.length?f`<p>${x.fillIn[0]} <span class="required">*</span> ${x.fillIn[1]}</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(f`
      ${e.status===404?f`<strong>${x.notFoundTitle}</strong><p>${x.notFound} ${x.chooseInMenu}</p>`:f`<strong>${x.failedTitle}</strong><p>${x.failed} ${x.tryLater}</p>`}
      <p>${x.errorID(e.id)}</p>`)}_onChange(e){this._apply(e.detail.changes,e.detail.wait)}_onReset(){this._epoch++,this._apply(qt(N,_e),0)}async _apply(e,t){var i=me(N.flatMap(D),this._query,e),n=st(U,i),s=document.activeElement!==document.body;if(this._path!==U){this._query=i;var o=new URL(this._load.url,window.location.origin),u=le(this._path)?.params||[];i=me(u,o.search,e),i!==W(o.search,u)&&this._loadContent(st(o.pathname,i),!0,t)}else N.some(function(h){return!_e[h.name]&&Oe(h,i)})?(this._stopLoad(),this._endFeedback(),this._loading=!1,this._path=U,this._query=i):n===this._shownURL&&!P.error?(this._load&&this._cancelLoad(),this._query=i):n!==this._load?.url&&this._loadContent(n,!0,t);await this.updateComplete,await this.renderRoot.querySelector("bino-chips").updateComplete,s&&document.activeElement===document.body&&this._focusStart()}_follow(e,t){if(this._closeSheet(),e!==le(U)){var i=new URLSearchParams(t),n=N.map(D).filter(function(o){return i.has(o[0])||i.has(o[1])}).flat(),s=(e.params||[]).filter(function(o){return!i.has(o)&&!n.includes(o)});t=[W(this._query,s),i.toString()].filter(Boolean).join("&")}this._navigateTo(st(e.path,t.replace(/^\?/,"")))}_navigateTo(e){this._loadContent(e,!0)}async _loadContent(e,t,i){this._load||(this._focused=ci()),this._stopLoad();var n=new AbortController;this._load={stop:n,url:e,isBack:!t};var s=we(e)===we(U);this._showTarget(e,s),this._startFeedback(e,s);try{if(i&&await ot(i),n.signal.aborted)return;if(P.error){this._loadWhole(e,t);return}var o=await this._fetchPage(e,n.signal,!0);if(n.signal.aborted)return;if(o.config.version!==P.version){this._loadWhole(e,t);return}if(o.report&&(await gi(o.report,n.signal),await this._drawHidden(o.report,n.signal),n.signal.aborted))return}catch(u){if(n.signal.aborted)return;console.error("bino: navigation failed",u),this._cancelLoad(),this._showLoadError(u);return}Ue=o.config.missingParams||[],ae=o.config.invalidParams||[],_e=o.config.fixedParams||{},N=o.config.queryParams||[],U=o.config.currentPath||U,ye=o.config.readAt,document.documentElement.lang=o.language,x=Xe(o.language),o.report?(this._shownReport()||this._closeSheet(),this._swap(s&&t)):this._showMissingParamsMessage(),t&&e!==xe()&&history.pushState(history.state+1,"",e),document.title=o.title,this._load=null,this._endFeedback(),this._pageIsShown(),(i===void 0||!s)&&this._epoch++,this._restoreFocus()}_loadWhole(e,t){var i=this;this._load.stop.signal.addEventListener("abort",function(){window.stop()}),window.addEventListener("pagehide",function(){i._load=null,i._giveUp()},{once:!0}),t?window.location.assign(e):window.location.reload()}async _fetchPage(e,t,i){var{response:n,text:s}=await jt(e,t),o=n.headers.get("Retry-After");if(i&&n.status===503&&o&&o<=30)return await ot(o*1e3),this._fetchPage(e,t,!1);if(n.status===429)throw $e(x.tooMany,o>0?x.tryIn(o):x.tryLater);var u=new DOMParser,h=u.parseFromString(s,"text/html"),v=h.getElementById("bino-serve-config")?.textContent||"",$=v.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);if(!$)throw $e(n.ok?x.noReportPage:x.status(n.status));var g=JSON.parse($[1]);if(g.error)throw g.error.status===404?$e(x.notFound,x.chooseInMenu,g.error.id):$e(x.failed,x.tryLater,g.error.id);var m=u.parseFromString(Ye(g.initialContextBase64),"text/html").querySelector("bn-context");return{config:g,title:h.title,language:h.documentElement.lang,report:m}}_shownReport(){return this.querySelector("bn-context:not(.bino-next, .bino-old)")}async _drawHidden(e,t){if(await Promise.race([this._started,ot(2e3)]),!t.aborted){He="";var i=this._shownReport();this._oldSeparator=i&&i.getAttribute("group-separator"),this._mustCover=!!i&&this._oldSeparator!==e.getAttribute("group-separator"),this._mustCover&&(this._covered=this._measurePage(),i.removeAttribute("group-separator")),e.classList.add("bino-next"),e.inert=!0,this._next=e,this._paper=document.createElement("style"),this._paper.textContent=Array.from(document.querySelectorAll("style[data-bn-page-size]"),function(n){return n.textContent}).pop()||"",e.append(this._paper),this.prepend(e),this._fit.rebind(),await Ge(e,t)}}_swap(e){var t=this._next,i=this._shownReport(),n=this._outlet,s=e?n.scrollTop:0,o=i&&i.getBoundingClientRect().top;if(this._next=null,this._paper.remove(),this._removeBanners(),t.classList.remove("bino-next"),t.inert=!1,i&&this._covered)i.remove();else if(i){i.classList.add("bino-old"),i.inert=!0;var u=this._fit;setTimeout(function(){i.remove(),u.rebind()},200)}if(this._fit.rebind(),n.scrollTop=s,i){var h=o-n.getBoundingClientRect().top+n.scrollTop;i.style.top=h+"px",i.style.height=Math.max(0,Math.max(t.offsetHeight,n.clientHeight)-h)+"px"}}_showTarget(e,t){this._path=t?U:we(e),t&&(this._query=new URL(e,window.location.origin).search),this._loading=!0}_startFeedback(e,t){var i=this,n=le(e)?.title;this._timers.forEach(clearTimeout),this._loadingText="",this._late=!1,this._mustCover=!1,this._timers=[setTimeout(function(){i._busy=!0,i._covered=(!t||i._mustCover)&&i._measurePage();var s=i._shownReport();s&&s.classList.toggle("bino-pale",!i._covered)},100),setTimeout(function(){i._loadingText=x.loading(n)},600),setTimeout(function(){i._late=!0},3e3)]}_endFeedback(){this._timers.forEach(clearTimeout),this._busy=!1,this._covered=!1,this._loadingText="",this._late=!1;var e=this._shownReport();e&&e.classList.remove("bino-pale")}_measurePage(){var e=Array.from(this.querySelectorAll("bn-context:not(.bino-next, .bino-old) > bn-layout-page"),function(n){return n.getBoundingClientRect()}),t=this._outlet.getBoundingClientRect(),i=e.find(function(n){return n.bottom>t.top});return i?(this._emptyPage={top:e[0].top-t.top+this._outlet.scrollTop+"px",left:i.left-t.left+"px",width:i.width+"px",height:i.height+"px"},!0):!1}_stopLoad(){if(this._load&&(this._load.stop.abort(),this._load=null,this._next)){this._next.remove(),this._next=null;var e=this._shownReport();if(e){this._oldSeparator&&e.setAttribute("group-separator",this._oldSeparator);var t=document.createComment("");e.append(t),t.remove()}this._fit.rebind()}}async _giveUp(){if(this._stopLoad(),this._endFeedback(),this._path=U,this._query=new URL(this._shownURL,window.location.origin).search,this._loading=!1,this._mustCover){if(this._covered=this._measurePage(),await Ge(this._shownReport()),this._load)return;this._covered=!1}this._restoreFocus()}async _restoreFocus(){await this.updateComplete;var e=window.parent===window||document.hasFocus();!e||document.activeElement!==document.body||(this._focused.focus({preventScroll:!0}),this._focused!==document.body&&document.activeElement===document.body&&this._focusStart())}_focusStart(){this.renderRoot.querySelector(this.sheetOpen?"#close":"h1").focus({preventScroll:!0})}_cancelLoad(){if(this._giveUp(),this._shownURL!==xe()){var e=this._shownEntry-history.state;e?history.go(e):history.replaceState(history.state,"",this._shownURL)}}_onPopState(){if(this._shownURL!==xe()){this._loadContent(xe(),!1);return}history.state===null&&history.replaceState(this._shownEntry+1,""),this._shownEntry=history.state,this._load?.isBack&&this._giveUp()}_showLoadError(e){this._loadError&&this._loadError.remove(),this._loadError=this._addBanner(f`
      <strong>${x.loadFailedTitle}</strong>
      <p>${e.message} ${e.help||x.tryAgain}</p>
      ${e.id?f`<p>${x.errorID(e.id)}</p>`:""}
      <p>${x.notChanged}</p>`)}};customElements.define("bino-serve-shell",lt);document.addEventListener("click",function(r){if(!(r.defaultPrevented||r.button||r.metaKey||r.ctrlKey||r.shiftKey||r.altKey)){var e=r.composedPath().find(function(o){return o.matches?.("a[href]")});if(!(!e||(e.getAttribute("target")||"_self")!=="_self")){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var i=new URL(t,window.location.origin),n=le(i.pathname),s=document.querySelector("bino-serve-shell");n&&s&&(r.preventDefault(),s._follow(n,i.search))}}}});window.addEventListener("popstate",function(){var r=document.querySelector("bino-serve-shell");r&&r._onPopState()});P.error||history.replaceState(history.state||0,"",Dt+window.location.hash);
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
