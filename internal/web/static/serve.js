var Me=globalThis,Ce=Me.ShadowRoot&&(Me.ShadyCSS===void 0||Me.ShadyCSS.nativeShadow)&&"adoptedStyleSheets"in Document.prototype&&"replace"in CSSStyleSheet.prototype,Ye=Symbol(),At=new WeakMap,fe=class{constructor(e,t,i){if(this._$cssResult$=!0,i!==Ye)throw Error("CSSResult is not constructable. Use `unsafeCSS` or `css` instead.");this.cssText=e,this.t=t}get styleSheet(){let e=this.o,t=this.t;if(Ce&&e===void 0){let i=t!==void 0&&t.length===1;i&&(e=At.get(t)),e===void 0&&((this.o=e=new CSSStyleSheet).replaceSync(this.cssText),i&&At.set(t,e))}return e}toString(){return this.cssText}},kt=r=>new fe(typeof r=="string"?r:r+"",void 0,Ye),C=(r,...e)=>{let t=r.length===1?r[0]:e.reduce((i,n,s)=>i+(o=>{if(o._$cssResult$===!0)return o.cssText;if(typeof o=="number")return o;throw Error("Value passed to 'css' function must be a 'css' function result: "+o+". Use 'unsafeCSS' to pass non-literal values, but take care to ensure page security.")})(n)+r[s+1],r[0]);return new fe(t,r,Ye)},St=(r,e)=>{if(Ce)r.adoptedStyleSheets=e.map(t=>t instanceof CSSStyleSheet?t:t.styleSheet);else for(let t of e){let i=document.createElement("style"),n=Me.litNonce;n!==void 0&&i.setAttribute("nonce",n),i.textContent=t.cssText,r.appendChild(i)}},Qe=Ce?r=>r:r=>r instanceof CSSStyleSheet?(e=>{let t="";for(let i of e.cssRules)t+=i.cssText;return kt(t)})(r):r;var{is:_i,defineProperty:xi,getOwnPropertyDescriptor:wi,getOwnPropertyNames:yi,getOwnPropertySymbols:$i,getPrototypeOf:Ai}=Object,Le=globalThis,Et=Le.trustedTypes,ki=Et?Et.emptyScript:"",Si=Le.reactiveElementPolyfillSupport,me=(r,e)=>r,Xe={toAttribute(r,e){switch(e){case Boolean:r=r?ki:null;break;case Object:case Array:r=r==null?r:JSON.stringify(r)}return r},fromAttribute(r,e){let t=r;switch(e){case Boolean:t=r!==null;break;case Number:t=r===null?null:Number(r);break;case Object:case Array:try{t=JSON.parse(r)}catch{t=null}}return t}},Pt=(r,e)=>!_i(r,e),Tt={attribute:!0,type:String,converter:Xe,reflect:!1,useDefault:!1,hasChanged:Pt};Symbol.metadata??=Symbol("metadata"),Le.litPropertyMetadata??=new WeakMap;var W=class extends HTMLElement{static addInitializer(e){this._$Ei(),(this.l??=[]).push(e)}static get observedAttributes(){return this.finalize(),this._$Eh&&[...this._$Eh.keys()]}static createProperty(e,t=Tt){if(t.state&&(t.attribute=!1),this._$Ei(),this.prototype.hasOwnProperty(e)&&((t=Object.create(t)).wrapped=!0),this.elementProperties.set(e,t),!t.noAccessor){let i=Symbol(),n=this.getPropertyDescriptor(e,i,t);n!==void 0&&xi(this.prototype,e,n)}}static getPropertyDescriptor(e,t,i){let{get:n,set:s}=wi(this.prototype,e)??{get(){return this[t]},set(o){this[t]=o}};return{get:n,set(o){let d=n?.call(this);s?.call(this,o),this.requestUpdate(e,d,i)},configurable:!0,enumerable:!0}}static getPropertyOptions(e){return this.elementProperties.get(e)??Tt}static _$Ei(){if(this.hasOwnProperty(me("elementProperties")))return;let e=Ai(this);e.finalize(),e.l!==void 0&&(this.l=[...e.l]),this.elementProperties=new Map(e.elementProperties)}static finalize(){if(this.hasOwnProperty(me("finalized")))return;if(this.finalized=!0,this._$Ei(),this.hasOwnProperty(me("properties"))){let t=this.properties,i=[...yi(t),...$i(t)];for(let n of i)this.createProperty(n,t[n])}let e=this[Symbol.metadata];if(e!==null){let t=litPropertyMetadata.get(e);if(t!==void 0)for(let[i,n]of t)this.elementProperties.set(i,n)}this._$Eh=new Map;for(let[t,i]of this.elementProperties){let n=this._$Eu(t,i);n!==void 0&&this._$Eh.set(n,t)}this.elementStyles=this.finalizeStyles(this.styles)}static finalizeStyles(e){let t=[];if(Array.isArray(e)){let i=new Set(e.flat(1/0).reverse());for(let n of i)t.unshift(Qe(n))}else e!==void 0&&t.push(Qe(e));return t}static _$Eu(e,t){let i=t.attribute;return i===!1?void 0:typeof i=="string"?i:typeof e=="string"?e.toLowerCase():void 0}constructor(){super(),this._$Ep=void 0,this.isUpdatePending=!1,this.hasUpdated=!1,this._$Em=null,this._$Ev()}_$Ev(){this._$ES=new Promise(e=>this.enableUpdating=e),this._$AL=new Map,this._$E_(),this.requestUpdate(),this.constructor.l?.forEach(e=>e(this))}addController(e){(this._$EO??=new Set).add(e),this.renderRoot!==void 0&&this.isConnected&&e.hostConnected?.()}removeController(e){this._$EO?.delete(e)}_$E_(){let e=new Map,t=this.constructor.elementProperties;for(let i of t.keys())this.hasOwnProperty(i)&&(e.set(i,this[i]),delete this[i]);e.size>0&&(this._$Ep=e)}createRenderRoot(){let e=this.shadowRoot??this.attachShadow(this.constructor.shadowRootOptions);return St(e,this.constructor.elementStyles),e}connectedCallback(){this.renderRoot??=this.createRenderRoot(),this.enableUpdating(!0),this._$EO?.forEach(e=>e.hostConnected?.())}enableUpdating(e){}disconnectedCallback(){this._$EO?.forEach(e=>e.hostDisconnected?.())}attributeChangedCallback(e,t,i){this._$AK(e,i)}_$ET(e,t){let i=this.constructor.elementProperties.get(e),n=this.constructor._$Eu(e,i);if(n!==void 0&&i.reflect===!0){let s=(i.converter?.toAttribute!==void 0?i.converter:Xe).toAttribute(t,i.type);this._$Em=e,s==null?this.removeAttribute(n):this.setAttribute(n,s),this._$Em=null}}_$AK(e,t){let i=this.constructor,n=i._$Eh.get(e);if(n!==void 0&&this._$Em!==n){let s=i.getPropertyOptions(n),o=typeof s.converter=="function"?{fromAttribute:s.converter}:s.converter?.fromAttribute!==void 0?s.converter:Xe;this._$Em=n;let d=o.fromAttribute(t,s.type);this[n]=d??this._$Ej?.get(n)??d,this._$Em=null}}requestUpdate(e,t,i,n=!1,s){if(e!==void 0){let o=this.constructor;if(n===!1&&(s=this[e]),i??=o.getPropertyOptions(e),!((i.hasChanged??Pt)(s,t)||i.useDefault&&i.reflect&&s===this._$Ej?.get(e)&&!this.hasAttribute(o._$Eu(e,i))))return;this.C(e,t,i)}this.isUpdatePending===!1&&(this._$ES=this._$EP())}C(e,t,{useDefault:i,reflect:n,wrapped:s},o){i&&!(this._$Ej??=new Map).has(e)&&(this._$Ej.set(e,o??t??this[e]),s!==!0||o!==void 0)||(this._$AL.has(e)||(this.hasUpdated||i||(t=void 0),this._$AL.set(e,t)),n===!0&&this._$Em!==e&&(this._$Eq??=new Set).add(e))}async _$EP(){this.isUpdatePending=!0;try{await this._$ES}catch(t){Promise.reject(t)}let e=this.scheduleUpdate();return e!=null&&await e,!this.isUpdatePending}scheduleUpdate(){return this.performUpdate()}performUpdate(){if(!this.isUpdatePending)return;if(!this.hasUpdated){if(this.renderRoot??=this.createRenderRoot(),this._$Ep){for(let[n,s]of this._$Ep)this[n]=s;this._$Ep=void 0}let i=this.constructor.elementProperties;if(i.size>0)for(let[n,s]of i){let{wrapped:o}=s,d=this[n];o!==!0||this._$AL.has(n)||d===void 0||this.C(n,void 0,s,d)}}let e=!1,t=this._$AL;try{e=this.shouldUpdate(t),e?(this.willUpdate(t),this._$EO?.forEach(i=>i.hostUpdate?.()),this.update(t)):this._$EM()}catch(i){throw e=!1,this._$EM(),i}e&&this._$AE(t)}willUpdate(e){}_$AE(e){this._$EO?.forEach(t=>t.hostUpdated?.()),this.hasUpdated||(this.hasUpdated=!0,this.firstUpdated(e)),this.updated(e)}_$EM(){this._$AL=new Map,this.isUpdatePending=!1}get updateComplete(){return this.getUpdateComplete()}getUpdateComplete(){return this._$ES}shouldUpdate(e){return!0}update(e){this._$Eq&&=this._$Eq.forEach(t=>this._$ET(t,this[t])),this._$EM()}updated(e){}firstUpdated(e){}};W.elementStyles=[],W.shadowRootOptions={mode:"open"},W[me("elementProperties")]=new Map,W[me("finalized")]=new Map,Si?.({ReactiveElement:W}),(Le.reactiveElementVersions??=[]).push("2.1.2");var Je=globalThis,Rt=r=>r,Oe=Je.trustedTypes,Mt=Oe?Oe.createPolicy("lit-html",{createHTML:r=>r}):void 0,et="$lit$",K=`lit$${Math.random().toFixed(9).slice(2)}$`,tt="?"+K,Ei=`<${tt}>`,Z=document,be=()=>Z.createComment(""),ve=r=>r===null||typeof r!="object"&&typeof r!="function",it=Array.isArray,Ft=r=>it(r)||typeof r?.[Symbol.iterator]=="function",Ze=`[ 	
\f\r]`,ge=/<(?:(!--|\/[^a-zA-Z])|(\/?[a-zA-Z][^>\s]*)|(\/?$))/g,Ct=/-->/g,Lt=/>/g,Q=RegExp(`>|${Ze}(?:([^\\s"'>=/]+)(${Ze}*=${Ze}*(?:[^ 	
\f\r"'\`<>=]|("|')|))|$)`,"g"),Ot=/'/g,qt=/"/g,Nt=/^(?:script|style|textarea|title)$/i,rt=r=>(e,...t)=>({_$litType$:r,strings:e,values:t}),p=rt(1),F=rt(2),Zi=rt(3),B=Symbol.for("lit-noChange"),k=Symbol.for("lit-nothing"),Bt=new WeakMap,X=Z.createTreeWalker(Z,129);function Ut(r,e){if(!it(r)||!r.hasOwnProperty("raw"))throw Error("invalid template strings array");return Mt!==void 0?Mt.createHTML(e):e}var Ht=(r,e)=>{let t=r.length-1,i=[],n,s=e===2?"<svg>":e===3?"<math>":"",o=ge;for(let d=0;d<t;d++){let a=r[d],v,_,f=-1,c=0;for(;c<a.length&&(o.lastIndex=c,_=o.exec(a),_!==null);)c=o.lastIndex,o===ge?_[1]==="!--"?o=Ct:_[1]!==void 0?o=Lt:_[2]!==void 0?(Nt.test(_[2])&&(n=RegExp("</"+_[2],"g")),o=Q):_[3]!==void 0&&(o=Q):o===Q?_[0]===">"?(o=n??ge,f=-1):_[1]===void 0?f=-2:(f=o.lastIndex-_[2].length,v=_[1],o=_[3]===void 0?Q:_[3]==='"'?qt:Ot):o===qt||o===Ot?o=Q:o===Ct||o===Lt?o=ge:(o=Q,n=void 0);let S=o===Q&&r[d+1].startsWith("/>")?" ":"";s+=o===ge?a+Ei:f>=0?(i.push(v),a.slice(0,f)+et+a.slice(f)+K+S):a+K+(f===-2?d:S)}return[Ut(r,s+(r[t]||"<?>")+(e===2?"</svg>":e===3?"</math>":"")),i]},_e=class r{constructor({strings:e,_$litType$:t},i){let n;this.parts=[];let s=0,o=0,d=e.length-1,a=this.parts,[v,_]=Ht(e,t);if(this.el=r.createElement(v,i),X.currentNode=this.el.content,t===2||t===3){let f=this.el.content.firstChild;f.replaceWith(...f.childNodes)}for(;(n=X.nextNode())!==null&&a.length<d;){if(n.nodeType===1){if(n.hasAttributes())for(let f of n.getAttributeNames())if(f.endsWith(et)){let c=_[o++],S=n.getAttribute(f).split(K),A=/([.?@])?(.*)/.exec(c);a.push({type:1,index:s,name:A[2],strings:S,ctor:A[1]==="."?Be:A[1]==="?"?Fe:A[1]==="@"?Ne:ee}),n.removeAttribute(f)}else f.startsWith(K)&&(a.push({type:6,index:s}),n.removeAttribute(f));if(Nt.test(n.tagName)){let f=n.textContent.split(K),c=f.length-1;if(c>0){n.textContent=Oe?Oe.emptyScript:"";for(let S=0;S<c;S++)n.append(f[S],be()),X.nextNode(),a.push({type:2,index:++s});n.append(f[c],be())}}}else if(n.nodeType===8)if(n.data===tt)a.push({type:2,index:s});else{let f=-1;for(;(f=n.data.indexOf(K,f+1))!==-1;)a.push({type:7,index:s}),f+=K.length-1}s++}}static createElement(e,t){let i=Z.createElement("template");return i.innerHTML=e,i}};function J(r,e,t=r,i){if(e===B)return e;let n=i!==void 0?t._$Co?.[i]:t._$Cl,s=ve(e)?void 0:e._$litDirective$;return n?.constructor!==s&&(n?._$AO?.(!1),s===void 0?n=void 0:(n=new s(r),n._$AT(r,t,i)),i!==void 0?(t._$Co??=[])[i]=n:t._$Cl=n),n!==void 0&&(e=J(r,n._$AS(r,e.values),n,i)),e}var qe=class{constructor(e,t){this._$AV=[],this._$AN=void 0,this._$AD=e,this._$AM=t}get parentNode(){return this._$AM.parentNode}get _$AU(){return this._$AM._$AU}u(e){let{el:{content:t},parts:i}=this._$AD,n=(e?.creationScope??Z).importNode(t,!0);X.currentNode=n;let s=X.nextNode(),o=0,d=0,a=i[0];for(;a!==void 0;){if(o===a.index){let v;a.type===2?v=new ne(s,s.nextSibling,this,e):a.type===1?v=new a.ctor(s,a.name,a.strings,this,e):a.type===6&&(v=new Ue(s,this,e)),this._$AV.push(v),a=i[++d]}o!==a?.index&&(s=X.nextNode(),o++)}return X.currentNode=Z,n}p(e){let t=0;for(let i of this._$AV)i!==void 0&&(i.strings!==void 0?(i._$AI(e,i,t),t+=i.strings.length-2):i._$AI(e[t])),t++}},ne=class r{get _$AU(){return this._$AM?._$AU??this._$Cv}constructor(e,t,i,n){this.type=2,this._$AH=k,this._$AN=void 0,this._$AA=e,this._$AB=t,this._$AM=i,this.options=n,this._$Cv=n?.isConnected??!0}get parentNode(){let e=this._$AA.parentNode,t=this._$AM;return t!==void 0&&e?.nodeType===11&&(e=t.parentNode),e}get startNode(){return this._$AA}get endNode(){return this._$AB}_$AI(e,t=this){e=J(this,e,t),ve(e)?e===k||e==null||e===""?(this._$AH!==k&&this._$AR(),this._$AH=k):e!==this._$AH&&e!==B&&this._(e):e._$litType$!==void 0?this.$(e):e.nodeType!==void 0?this.T(e):Ft(e)?this.k(e):this._(e)}O(e){return this._$AA.parentNode.insertBefore(e,this._$AB)}T(e){this._$AH!==e&&(this._$AR(),this._$AH=this.O(e))}_(e){this._$AH!==k&&ve(this._$AH)?this._$AA.nextSibling.data=e:this.T(Z.createTextNode(e)),this._$AH=e}$(e){let{values:t,_$litType$:i}=e,n=typeof i=="number"?this._$AC(e):(i.el===void 0&&(i.el=_e.createElement(Ut(i.h,i.h[0]),this.options)),i);if(this._$AH?._$AD===n)this._$AH.p(t);else{let s=new qe(n,this),o=s.u(this.options);s.p(t),this.T(o),this._$AH=s}}_$AC(e){let t=Bt.get(e.strings);return t===void 0&&Bt.set(e.strings,t=new _e(e)),t}k(e){it(this._$AH)||(this._$AH=[],this._$AR());let t=this._$AH,i,n=0;for(let s of e)n===t.length?t.push(i=new r(this.O(be()),this.O(be()),this,this.options)):i=t[n],i._$AI(s),n++;n<t.length&&(this._$AR(i&&i._$AB.nextSibling,n),t.length=n)}_$AR(e=this._$AA.nextSibling,t){for(this._$AP?.(!1,!0,t);e!==this._$AB;){let i=Rt(e).nextSibling;Rt(e).remove(),e=i}}setConnected(e){this._$AM===void 0&&(this._$Cv=e,this._$AP?.(e))}},ee=class{get tagName(){return this.element.tagName}get _$AU(){return this._$AM._$AU}constructor(e,t,i,n,s){this.type=1,this._$AH=k,this._$AN=void 0,this.element=e,this.name=t,this._$AM=n,this.options=s,i.length>2||i[0]!==""||i[1]!==""?(this._$AH=Array(i.length-1).fill(new String),this.strings=i):this._$AH=k}_$AI(e,t=this,i,n){let s=this.strings,o=!1;if(s===void 0)e=J(this,e,t,0),o=!ve(e)||e!==this._$AH&&e!==B,o&&(this._$AH=e);else{let d=e,a,v;for(e=s[0],a=0;a<s.length-1;a++)v=J(this,d[i+a],t,a),v===B&&(v=this._$AH[a]),o||=!ve(v)||v!==this._$AH[a],v===k?e=k:e!==k&&(e+=(v??"")+s[a+1]),this._$AH[a]=v}o&&!n&&this.j(e)}j(e){e===k?this.element.removeAttribute(this.name):this.element.setAttribute(this.name,e??"")}},Be=class extends ee{constructor(){super(...arguments),this.type=3}j(e){this.element[this.name]=e===k?void 0:e}},Fe=class extends ee{constructor(){super(...arguments),this.type=4}j(e){this.element.toggleAttribute(this.name,!!e&&e!==k)}},Ne=class extends ee{constructor(e,t,i,n,s){super(e,t,i,n,s),this.type=5}_$AI(e,t=this){if((e=J(this,e,t,0)??k)===B)return;let i=this._$AH,n=e===k&&i!==k||e.capture!==i.capture||e.once!==i.once||e.passive!==i.passive,s=e!==k&&(i===k||n);n&&this.element.removeEventListener(this.name,this,i),s&&this.element.addEventListener(this.name,this,e),this._$AH=e}handleEvent(e){typeof this._$AH=="function"?this._$AH.call(this.options?.host??this.element,e):this._$AH.handleEvent(e)}},Ue=class{constructor(e,t,i){this.element=e,this.type=6,this._$AN=void 0,this._$AM=t,this.options=i}get _$AU(){return this._$AM._$AU}_$AI(e){J(this,e)}},It={M:et,P:K,A:tt,C:1,L:Ht,R:qe,D:Ft,V:J,I:ne,H:ee,N:Fe,U:Ne,B:Be,F:Ue},Ti=Je.litHtmlPolyfillSupport;Ti?.(_e,ne),(Je.litHtmlVersions??=[]).push("3.3.2");var He=(r,e,t)=>{let i=t?.renderBefore??e,n=i._$litPart$;if(n===void 0){let s=t?.renderBefore??null;i._$litPart$=n=new ne(e.insertBefore(be(),s),s,void 0,t??{})}return n._$AI(r),n};var nt=globalThis,M=class extends W{constructor(){super(...arguments),this.renderOptions={host:this},this._$Do=void 0}createRenderRoot(){let e=super.createRenderRoot();return this.renderOptions.renderBefore??=e.firstChild,e}update(e){let t=this.render();this.hasUpdated||(this.renderOptions.isConnected=this.isConnected),super.update(e),this._$Do=He(t,this.renderRoot,this.renderOptions)}connectedCallback(){super.connectedCallback(),this._$Do?.setConnected(!0)}disconnectedCallback(){super.disconnectedCallback(),this._$Do?.setConnected(!1)}render(){return B}};M._$litElement$=!0,M.finalized=!0,nt.litElementHydrateSupport?.({LitElement:M});var Pi=nt.litElementPolyfillSupport;Pi?.({LitElement:M});(nt.litElementVersions??=[]).push("4.2.2");var z={ATTRIBUTE:1,CHILD:2,PROPERTY:3,BOOLEAN_ATTRIBUTE:4,EVENT:5,ELEMENT:6},se=r=>(...e)=>({_$litDirective$:r,values:e}),G=class{constructor(e){}get _$AU(){return this._$AM._$AU}_$AT(e,t,i){this._$Ct=e,this._$AM=t,this._$Ci=i}_$AS(e,t){return this.update(e,t)}update(e,t){return this.render(...t)}};var Dt="important",Ri=" !"+Dt,Ie=se(class extends G{constructor(r){if(super(r),r.type!==z.ATTRIBUTE||r.name!=="style"||r.strings?.length>2)throw Error("The `styleMap` directive must be used in the `style` attribute and must be the only part in the attribute.")}render(r){return Object.keys(r).reduce((e,t)=>{let i=r[t];return i==null?e:e+`${t=t.includes("-")?t:t.replace(/(?:^(webkit|moz|ms|o)|)(?=[A-Z])/g,"-$&").toLowerCase()}:${i};`},"")}update(r,[e]){let{style:t}=r.element;if(this.ft===void 0)return this.ft=new Set(Object.keys(e)),this.render(e);for(let i of this.ft)e[i]==null&&(this.ft.delete(i),i.includes("-")?t.removeProperty(i):t[i]=null);for(let i in e){let n=e[i];if(n!=null){this.ft.add(i);let s=typeof n=="string"&&n.endsWith(Ri);i.includes("-")||s?t.setProperty(i,s?n.slice(0,-11):n,s?Dt:""):t[i]=n}}return B}});var Mi=(function(){"use strict";let r=()=>{},e={morphStyle:"outerHTML",callbacks:{beforeNodeAdded:r,afterNodeAdded:r,beforeNodeMorphed:r,afterNodeMorphed:r,beforeNodeRemoved:r,afterNodeRemoved:r,beforeAttributeUpdated:r},head:{style:"merge",shouldPreserve:c=>c.getAttribute("im-preserve")==="true",shouldReAppend:c=>c.getAttribute("im-re-append")==="true",shouldRemove:r,afterHeadMorphed:r},restoreFocus:!0};function t(c,S,A={}){c=_(c);let P=f(S),T=v(c,P,A),$=n(T,()=>d(T,c,P,u=>u.morphStyle==="innerHTML"?(s(u,c,P),Array.from(c.childNodes)):i(u,c,P)));return T.pantry.remove(),$}function i(c,S,A){let P=f(S);return s(c,P,A,S,S.nextSibling),Array.from(P.childNodes)}function n(c,S){if(!c.config.restoreFocus)return S();let A=document.activeElement;if(!(A instanceof HTMLInputElement||A instanceof HTMLTextAreaElement))return S();let{id:P,selectionStart:T,selectionEnd:$}=A,u=S();return P&&P!==document.activeElement?.getAttribute("id")&&(A=c.target.querySelector(`[id="${P}"]`),A?.focus()),A&&!A.selectionEnd&&$&&A.setSelectionRange(T,$),u}let s=(function(){function c(l,h,m,g=null,x=null){h instanceof HTMLTemplateElement&&m instanceof HTMLTemplateElement&&(h=h.content,m=m.content),g||=h.firstChild;for(let y of m.childNodes){if(g&&g!=x){let R=A(l,y,g,x);if(R){R!==g&&T(l,g,R),o(R,y,l),g=R.nextSibling;continue}}if(y instanceof Element){let R=y.getAttribute("id");if(l.persistentIds.has(R)){let V=$(h,R,g,l);o(V,y,l),g=V.nextSibling;continue}}let E=S(h,y,g,l);E&&(g=E.nextSibling)}for(;g&&g!=x;){let y=g;g=g.nextSibling,P(l,y)}}function S(l,h,m,g){if(g.callbacks.beforeNodeAdded(h)===!1)return null;if(g.idMap.has(h)){let x=document.createElement(h.tagName);return l.insertBefore(x,m),o(x,h,g),g.callbacks.afterNodeAdded(x),x}else{let x=document.importNode(h,!0);return l.insertBefore(x,m),g.callbacks.afterNodeAdded(x),x}}let A=(function(){function l(g,x,y,E){let R=null,V=x.nextSibling,$t=0,D=y;for(;D&&D!=E;){if(m(D,x)){if(h(g,D,x))return D;R===null&&(g.idMap.has(D)||(R=D))}if(R===null&&V&&m(D,V)&&($t++,V=V.nextSibling,$t>=2&&(R=void 0)),g.activeElementAndParents.includes(D))break;D=D.nextSibling}return R||null}function h(g,x,y){let E=g.idMap.get(x),R=g.idMap.get(y);if(!R||!E)return!1;for(let V of E)if(R.has(V))return!0;return!1}function m(g,x){let y=g,E=x;return y.nodeType===E.nodeType&&y.tagName===E.tagName&&(!y.getAttribute?.("id")||y.getAttribute?.("id")===E.getAttribute?.("id"))}return l})();function P(l,h){if(l.idMap.has(h))b(l.pantry,h,null);else{if(l.callbacks.beforeNodeRemoved(h)===!1)return;h.parentNode?.removeChild(h),l.callbacks.afterNodeRemoved(h)}}function T(l,h,m){let g=h;for(;g&&g!==m;){let x=g;g=g.nextSibling,P(l,x)}return g}function $(l,h,m,g){let x=g.target.getAttribute?.("id")===h&&g.target||g.target.querySelector(`[id="${h}"]`)||g.pantry.querySelector(`[id="${h}"]`);return u(x,g),b(l,x,m),x}function u(l,h){let m=l.getAttribute("id");for(;l=l.parentNode;){let g=h.idMap.get(l);g&&(g.delete(m),g.size||h.idMap.delete(l))}}function b(l,h,m){if(l.moveBefore)try{l.moveBefore(h,m)}catch{l.insertBefore(h,m)}else l.insertBefore(h,m)}return c})(),o=(function(){function c(u,b,l){return l.ignoreActive&&u===document.activeElement?null:(l.callbacks.beforeNodeMorphed(u,b)===!1||(u instanceof HTMLHeadElement&&l.head.ignore||(u instanceof HTMLHeadElement&&l.head.style!=="morph"?a(u,b,l):(S(u,b,l),$(u,l)||s(l,u,b))),l.callbacks.afterNodeMorphed(u,b)),u)}function S(u,b,l){let h=b.nodeType;if(h===1){let m=u,g=b,x=m.attributes,y=g.attributes;for(let E of y)T(E.name,m,"update",l)||m.getAttribute(E.name)!==E.value&&m.setAttribute(E.name,E.value);for(let E=x.length-1;0<=E;E--){let R=x[E];if(R&&!g.hasAttribute(R.name)){if(T(R.name,m,"remove",l))continue;m.removeAttribute(R.name)}}$(m,l)||A(m,g,l)}(h===8||h===3)&&u.nodeValue!==b.nodeValue&&(u.nodeValue=b.nodeValue)}function A(u,b,l){if(u instanceof HTMLInputElement&&b instanceof HTMLInputElement&&b.type!=="file"){let h=b.value,m=u.value;P(u,b,"checked",l),P(u,b,"disabled",l),b.hasAttribute("value")?m!==h&&(T("value",u,"update",l)||(u.setAttribute("value",h),u.value=h)):T("value",u,"remove",l)||(u.value="",u.removeAttribute("value"))}else if(u instanceof HTMLOptionElement&&b instanceof HTMLOptionElement)P(u,b,"selected",l);else if(u instanceof HTMLTextAreaElement&&b instanceof HTMLTextAreaElement){let h=b.value,m=u.value;if(T("value",u,"update",l))return;h!==m&&(u.value=h),u.firstChild&&u.firstChild.nodeValue!==h&&(u.firstChild.nodeValue=h)}}function P(u,b,l,h){let m=b[l],g=u[l];if(m!==g){let x=T(l,u,"update",h);x||(u[l]=b[l]),m?x||u.setAttribute(l,""):T(l,u,"remove",h)||u.removeAttribute(l)}}function T(u,b,l,h){return u==="value"&&h.ignoreActiveValue&&b===document.activeElement?!0:h.callbacks.beforeAttributeUpdated(u,b,l)===!1}function $(u,b){return!!b.ignoreActiveValue&&u===document.activeElement&&u!==document.body}return c})();function d(c,S,A,P){if(c.head.block){let T=S.querySelector("head"),$=A.querySelector("head");if(T&&$){let u=a(T,$,c);return Promise.all(u).then(()=>{let b=Object.assign(c,{head:{block:!1,ignore:!0}});return P(b)})}}return P(c)}function a(c,S,A){let P=[],T=[],$=[],u=[],b=new Map;for(let h of S.children)b.set(h.outerHTML,h);for(let h of c.children){let m=b.has(h.outerHTML),g=A.head.shouldReAppend(h),x=A.head.shouldPreserve(h);m||x?g?T.push(h):(b.delete(h.outerHTML),$.push(h)):A.head.style==="append"?g&&(T.push(h),u.push(h)):A.head.shouldRemove(h)!==!1&&T.push(h)}u.push(...b.values());let l=[];for(let h of u){let m=document.createRange().createContextualFragment(h.outerHTML).firstChild;if(A.callbacks.beforeNodeAdded(m)!==!1){if("href"in m&&m.href||"src"in m&&m.src){let g,x=new Promise(function(y){g=y});m.addEventListener("load",function(){g()}),l.push(x)}c.appendChild(m),A.callbacks.afterNodeAdded(m),P.push(m)}}for(let h of T)A.callbacks.beforeNodeRemoved(h)!==!1&&(c.removeChild(h),A.callbacks.afterNodeRemoved(h));return A.head.afterHeadMorphed(c,{added:P,kept:$,removed:T}),l}let v=(function(){function c(l,h,m){let{persistentIds:g,idMap:x}=u(l,h),y=S(m),E=y.morphStyle||"outerHTML";if(!["innerHTML","outerHTML"].includes(E))throw`Do not understand how to morph style ${E}`;return{target:l,newContent:h,config:y,morphStyle:E,ignoreActive:y.ignoreActive,ignoreActiveValue:y.ignoreActiveValue,restoreFocus:y.restoreFocus,idMap:x,persistentIds:g,pantry:A(),activeElementAndParents:P(l),callbacks:y.callbacks,head:y.head}}function S(l){let h=Object.assign({},e);return Object.assign(h,l),h.callbacks=Object.assign({},e.callbacks,l.callbacks),h.head=Object.assign({},e.head,l.head),h}function A(){let l=document.createElement("div");return l.hidden=!0,document.body.insertAdjacentElement("afterend",l),l}function P(l){let h=[],m=document.activeElement;if(m?.tagName!=="BODY"&&l.contains(m))for(;m&&(h.push(m),m!==l);)m=m.parentElement;return h}function T(l){let h=Array.from(l.querySelectorAll("[id]"));return l.getAttribute?.("id")&&h.push(l),h}function $(l,h,m,g){for(let x of g){let y=x.getAttribute("id");if(h.has(y)){let E=x;for(;E;){let R=l.get(E);if(R==null&&(R=new Set,l.set(E,R)),R.add(y),E===m)break;E=E.parentElement}}}}function u(l,h){let m=T(l),g=T(h),x=b(m,g),y=new Map;$(y,x,l,m);let E=h.__idiomorphRoot||h;return $(y,x,E,g),{persistentIds:x,idMap:y}}function b(l,h){let m=new Set,g=new Map;for(let{id:y,tagName:E}of l)g.has(y)?m.add(y):g.set(y,E);let x=new Set;for(let{id:y,tagName:E}of h)x.has(y)?m.add(y):g.get(y)===E&&x.add(y);for(let y of m)x.delete(y);return x}return c})(),{normalizeElement:_,normalizeParent:f}=(function(){let c=new WeakSet;function S($){return $ instanceof Document?$.documentElement:$}function A($){if($==null)return document.createElement("div");if(typeof $=="string")return A(T($));if(c.has($))return $;if($ instanceof Node){if($.parentNode)return new P($);{let u=document.createElement("div");return u.append($),u}}else{let u=document.createElement("div");for(let b of[...$])u.append(b);return u}}class P{constructor(u){this.originalNode=u,this.realParentNode=u.parentNode,this.previousSibling=u.previousSibling,this.nextSibling=u.nextSibling}get childNodes(){let u=[],b=this.previousSibling?this.previousSibling.nextSibling:this.realParentNode.firstChild;for(;b&&b!=this.nextSibling;)u.push(b),b=b.nextSibling;return u}querySelectorAll(u){return this.childNodes.reduce((b,l)=>{if(l instanceof Element){l.matches(u)&&b.push(l);let h=l.querySelectorAll(u);for(let m=0;m<h.length;m++)b.push(h[m])}return b},[])}insertBefore(u,b){return this.realParentNode.insertBefore(u,b)}moveBefore(u,b){return this.realParentNode.moveBefore(u,b)}get __idiomorphRoot(){return this.originalNode}}function T($){let u=new DOMParser,b=$.replace(/<svg(\s[^>]*>|>)([\s\S]*?)<\/svg>/gim,"");if(b.match(/<\/html>/)||b.match(/<\/head>/)||b.match(/<\/body>/)){let l=u.parseFromString($,"text/html");if(b.match(/<\/html>/))return c.add(l),l;{let h=l.firstChild;return h&&c.add(h),h}}else{let h=u.parseFromString("<body><template>"+$+"</template></body>","text/html").body.querySelector("template").content;return c.add(h),h}}return{normalizeElement:S,normalizeParent:A}})();return{morph:t,defaults:e}})();function zt(r){if(!r)return"";try{return new TextDecoder("utf-8").decode(Uint8Array.from(atob(r),function(e){return e.charCodeAt(0)}))}catch(e){return console.error("bino: decode failed",e),""}}function jt(){return customElements.get("bn-context")?Promise.resolve():customElements.whenDefined("bn-context")}function oe(r,e){return new Promise(function(t){var i=Gt(r);function n(){var{quiet:s,time:o}=i(),d=r.querySelector("bn-layout-page");s>=60&&(!d||d.offsetWidth>0)||o>=2e3||e?.aborted?t():setTimeout(n,16)}n()})}function Wt(r,e){return new Promise(function(t){var i=Gt(r),n=0;function s(){var{quiet:o,time:d,loads:a,hasEmpty:v}=i();(a||v&&d<1e4||Ci(r.parentElement))&&(n=d);var _=d-n,f=Math.min(o,_)>=120;e.aborted||r.offsetWidth>0&&(f||_>=2e3)?t(f):setTimeout(function(){requestAnimationFrame(s)},d<2e3?0:250)}s()})}function Kt(){window.componentRegisterIsRenderedResult=!1,window.componentRegisterFailures=[]}function Ci(r){return!!r?.querySelector("bn-dataset[src], bn-datasource[src]")&&!window.componentRegisterIsRenderedResult&&!window.componentRegisterFailures?.length}function Gt(r){var e=performance.now(),t=e,i=[];return function(){var n=performance.now(),{geometry:s,loads:o,hasEmpty:d}=Li(r);return(o||s.length!==i.length||s.some(function(a,v){return a!==i[v]}))&&(i=s,t=n),{quiet:n-t,time:n-e,loads:o,hasEmpty:d}}}function Li(r){var e=r.getBoundingClientRect(),t=[],i=document.fonts.status==="loading",n=!1;function s(o){o.querySelectorAll("*").forEach(function(d){var a=d.getBoundingClientRect();t.push(Math.round((a.x-e.x)*100),Math.round((a.y-e.y)*100),Math.round(a.width*100),Math.round(a.height*100)),(d.complete===!1||d.componentOnReady&&!d.classList.contains("hydrated"))&&(i=!0),st(d)&&!Vt(d)&&!Vt(d.shadowRoot)&&(n=!0),d.shadowRoot&&s(d.shadowRoot)})}return s(r),r.shadowRoot&&s(r.shadowRoot),{geometry:t,loads:i,hasEmpty:n}}function st(r){return r.localName.includes("-")&&!/^(bn|bino)-/.test(r.localName)}function Vt(r){return Array.from(r?.childNodes||[]).some(function(e){return e.localName?!/^(style|script|slot)$/.test(e.localName):e.nodeType===Node.TEXT_NODE&&!!e.data.trim()})}function Yt(r,e){var t=!1,i=0;function n(){t||(t=!0,setTimeout(function(){t=!1,s().length&&(clearTimeout(i),i=setTimeout(function(){document.querySelectorAll("bn-context").forEach(o)},150))},0))}function s(){return Array.from(document.querySelectorAll("bn-context")).filter(d)}function o(f){f.style.textRendering="geometricPrecision",f.offsetWidth,f.style.textRendering=""}function d(f){var c=getComputedStyle(f),S=f.clientWidth-parseFloat(c.paddingLeft)-parseFloat(c.paddingRight);if(S<=0)return!1;var A=f.classList.contains("bino-paged"),P=f.clientHeight-parseFloat(c.paddingTop)-parseFloat(c.paddingBottom),T=f.querySelectorAll(":scope > bn-layout-page"),$=!1,u=!1;return T.forEach(function(b){var l=b.offsetWidth,h=b.offsetHeight;if(!(l<=0)){var m=A&&e()>1,g=m&&!Array.from(b.querySelectorAll("*")).some(st)?e():1,x=Math.min(g,S/l,A?P/h:1),y=m&&!b.classList.contains("bino-drawn");b.classList.toggle("bino-draws",y&&x!==1),y&&(x=Math.min(1,x));var E=b.style.getPropertyValue("--bino-fit-scale");$||=E!==String(x),u||=!E,b.style.setProperty("--bino-fit-scale",String(x)),b.style.setProperty("--bino-fit-w",l+"px"),b.style.setProperty("--bino-fit-h",h+"px");var R=Math.min(T[0].offsetWidth/l,T[0].offsetHeight/h);b.style.setProperty("--bino-print-zoom",String(R<1?R*.99:1))}}),u&&o(f),$}var a=new ResizeObserver(n);a.observe(r);var v=new ResizeObserver(n);function _(){v.disconnect(),document.querySelectorAll("bn-context > bn-layout-page, bn-context.bino-paged").forEach(function(f){v.observe(f)}),s().forEach(o)}return{rebind:_,schedule:n}}function De(){for(var r=document.activeElement;r?.shadowRoot?.activeElement;)r=r.shadowRoot.activeElement;return r}function ae(){return window.parent===window||document.hasFocus()}function ot(r){for(var e of r.querySelectorAll("*")){if(e.matches("a[href], button, input")&&e.tabIndex>=0)return e;var t=e.shadowRoot&&ot(e.shadowRoot);if(t)return t}return null}function xe(r){return r?"#page="+(r+1):""}var ze=class{constructor(e,t){this.report=e,this.paged=!1,this.at=0,this._pages=Array.from(e.querySelectorAll(":scope > bn-layout-page")),this._contents=new Map,this._isMarked=!1,this._onDrawn=t,Kt()}get count(){return this._pages.length}get waiting(){return this._pages.filter(Qt).length}pageOf(e){var t=/^#page=(\d+)$/.exec(e);if(t)return Math.max(0,Math.min(Number(t[1]),this.count)-1);var i=Oi(e),n=i?this._pages.findIndex(s=>Xt(s,i)||Xt(this._contents.get(s),i)):0;return Math.max(0,n)}mostIn(e){var t=this._pages.map(function(i){var n=i.getBoundingClientRect();return Math.min(n.bottom,e.bottom)-Math.max(n.top,e.top)});return t.indexOf(Math.max(...t))}element(e){return this._pages[e]}setPaged(e){this.paged=e,this.paged&&!this._isMarked&&(this._isMarked=!0,this.drawAgain(),this._pages.forEach(t=>{if(this.report.ownerDocument!==document){var i=document.createDocumentFragment();i.append(...t.childNodes),this._contents.set(t,i)}})),this.report.classList.toggle("bino-paged",this.paged),delete this.report.dataset.turned,this.paged?this.show(this.at):this._pages.forEach(this._fill,this)}show(e){e!==this.at&&(this.report.dataset.turned=e>this.at?"on":"back"),this.at=e,this._pages.forEach(function(t,i){t.classList.toggle("bino-current",i===e)}),this._fill(this._pages[e])}drawAgain(){this._pages.forEach(function(e){e.classList.add("bino-waits"),e.classList.remove("bino-drawn")})}drawCurrent(e){return this._waitFor(this._pages[this.at],e)}async drawRest(){this.stop();for(var e=this._stop=new AbortController,t=this._pages.filter(Qt);t.length&&!e.signal.aborted;){var i=t.reduce((s,o)=>this._distance(o)<this._distance(s)?o:s);t.splice(t.indexOf(i),1);var n=this._fill(i)||i===this._pages[this.at];this._waitFor(i,e.signal),n&&await oe(i,e.signal)}}stop(){this._stop?.abort()}async _waitFor(e,t){var i=await Wt(e,t);t.aborted||(e.classList.remove("bino-waits"),e.classList.toggle("bino-drawn",i),this._onDrawn())}_distance(e){var t=this._pages.indexOf(e)-this.at;return t<0?-t+.5:t}_fill(e){var t=this._contents.get(e);return t?(this._contents.delete(e),e.append(t),!0):!1}};function Qt(r){return r.classList.contains("bino-waits")}function Oi(r){try{return decodeURIComponent(r.slice(1))}catch{return""}}function Xt(r,e){if(!r)return!1;var t='[id="'+CSS.escape(e)+'"]';return!!r.querySelector(t)||Array.from(r.querySelectorAll("bn-text[value]")).some(function(i){var n=document.createElement("template");return n.innerHTML=i.getAttribute("value"),!!n.content.querySelector(t)})}function H(r){return r.type==="number_range"?[r.name,r.name+"_max"]:[r.name]}function j(r,e){var t=new URLSearchParams(r),i=new URLSearchParams;return e.forEach(function(n){t.getAll(n).forEach(function(s){i.append(n,s)})}),i.toString()}function we(r,e,t){var i=new URLSearchParams(e);return Object.entries(t).forEach(function([n,s]){i.delete(n),(s||[]).forEach(function(o){i.append(n,o)})}),j(i,r)}function Jt(r){return(r.multiple?r.defaults||[]:[r.default??""]).filter(Boolean)}function ie(r,e){var t=new URLSearchParams(e).getAll(r.name);r.multiple||(t=t.slice(0,1));var i=t.filter(Boolean);return!i.length&&!(t.length&&r.allowEmpty)&&(i=Jt(r)),[...new Set(i)]}function le(r,e){return new URLSearchParams(e).get(r.name+"_max")||""}function ye(r,e){return r.required&&!ie(r,e).length}function $e(r){return r.type==="number_range"&&r.options?.min!==void 0&&r.options?.max!==void 0}function je(r,e,t){var{min:i,max:n}=r.options,s=function(o,d){var a=parseFloat(o);return isNaN(a)?d:Math.min(Math.max(a,i),n)};return[s(e,i),s(t,n)]}function Ve(r,e,t){var i=(r.options?.items||[]).filter(function(s){return s.value||!r.multiple}),n=e.filter(function(s){return!i.some(function(o){return o.value===s})});return n.map(function(s){return{value:s,label:s+(r.optionsFailed?"":" ("+t.notListed+")")}}).concat(i.map(function(s){return{value:s.value,label:s.label||s.value}}))}function Ae(r){return r.label||r.name}function te(r,e,t,i){var n=[e[0]||"",t];if($e(r)&&(n=je(r,...n).map(String)),r.type==="number_range"){var[s,o]=n.map(i.number);return!s&&!o?i.empty:o?s?s+" "+i.to+" "+o:i.to+" "+o:i.from+" "+s}if(r.type==="select"){var d=Ve(r,e,i);return e.length?e.map(function(v){return d.find(function(_){return _.value===v}).label}).join(", "):d.find(function(v){return!v.value})?.label||i.none}if(!e.length)return i.empty;if(r.type==="number")return i.number(e[0]);var a=r.type==="date"?new Date(e[0]+"T00:00"):r.type==="date_time"?new Date(e[0]):NaN;return isNaN(a)||new Date(e[0].slice(0,10)).getUTCDate()!==Number(e[0].slice(8,10))?e[0]:a.toLocaleString(i.locale,r.type==="date"?{dateStyle:"medium"}:{dateStyle:"medium",timeStyle:"short"})}function qi(r,e){var[t,i]=[e,""].map(function(n){var s=ie(r,n);if(r.type!=="number_range")return s.sort();var o=[s[0]||"",le(r,n)];return $e(r)?je(r,...o):o});return t.join(`
`)===i.join(`
`)}var Zt=3;function ei(r,e,t,i){return r.filter(function(n){return!t[n.name]&&!qi(n,e)}).flatMap(function(n){var s=ie(n,e),o=Ae(n)+": ",d=Object.fromEntries(H(n).map(function(_){return[_,null]})),a=!n.required;if(n.type!=="select"||!s.length||s.length>Zt){var v=o+(s.length>Zt?i.chosen(s.length):te(n,s,le(n,e),i));return[{param:n.name,text:v,name:v,changes:a?d:null}]}return n.multiple&&n.allowEmpty&&Jt(n).length&&(d={[n.name]:[""]}),s.map(function(_){var f=te(n,[_],"",i),c=s.filter(function(S){return S!==_});return{param:n.name,text:f,name:o+f,changes:c.length?{[n.name]:c}:a?d:null}})})}function ti(r,e){var t=r.filter(function(i){return!i.required&&!e[i.name]}).flatMap(H);return Object.fromEntries(t.map(function(i){return[i,null]}))}function N(r){return F`<svg class="icon" viewBox="0 0 24 24" aria-hidden="true">${r}</svg>`}var L={sidebar:N(F`<rect x="3.5" y="4.5" width="17" height="15" rx="1.5"/><path d="M9 4.5v15"/>`),menu:N(F`<path d="M4 6.5h16M4 12h16M4 17.5h16"/>`),close:N(F`<path d="M6 6l12 12M18 6L6 18"/>`),filter:N(F`<path d="M4 5h16l-6.2 7.4V19l-3.6-2v-4.6z"/>`),lock:N(F`<rect x="5.5" y="10.5" width="13" height="9" rx="1.5"/><path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5"/>`),down:N(F`<path d="M6 9.5l6 6 6-6"/>`),check:N(F`<path d="M5 12.5l4.5 4.5L19 7.5"/>`),less:N(F`<path d="M5.5 12h13"/>`),previous:N(F`<path d="M14.5 5l-7 7 7 7"/>`),next:N(F`<path d="M9.5 5l7 7-7 7"/>`),fluent:N(F`<path d="M5 4h14v6H5zM5 14h14v6H5z"/>`),paged:N(F`<path d="M5 4h14v16H5z"/>`),more:N(F`<path d="M5.5 12h13M12 5.5v13"/>`)};var Bi={locale:"en-GB",number:function(r){return r},sidebar:"Menu and filters",fold:"Fold the sidebar",unfold:"Open the sidebar",openSheet:"Open menu and filters",close:"Close",menu:"Pages",morePages:"More",filters:"Filters",openFilters:function(r){return"Open the filters"+(r?", "+r+" active":"")},readAt:"Data read on",chosen:function(r){return r+" chosen"},none:"No selection",empty:"empty",choose:"Please choose",notListed:"not in the list",optionsFailed:"Options could not be loaded.",badValue:"Enter a valid value.",chooseValue:"Choose a value.",chooseRange:"Choose a range.",fullRange:"Use the full range",required:"required",locked:"cannot be changed here",search:"Search",nothingFound:"Nothing found",from:"from",to:"to",minimum:"minimum",maximum:"maximum",less:"less",more:"more",activeFilters:"Active filters",remove:function(r){return"Remove "+r},reset:"Reset",resetAll:"Reset all filters",view:"View",views:{fluent:{name:"Fluent",label:"Fluent, all pages below each other"},paged:{name:"Pages",label:"Pages, one at a time"}},previousPage:"Previous page",nextPage:"Next page",pageOf:function(r,e){return"Page "+r+" of "+e},notPrinted:function(r,e){return r+" of "+e+(r===1?" pages is missing here. It was":" pages are missing here. They were")+" not drawn yet. Print again in a moment."},loading:function(r){return"Loading "+(r||"the page")+"."},late:"This takes longer than usual.",cancel:"Cancel",missingTitle:"Required parameters missing",refusedTitle:function(r){return r===1?"This value cannot be used":"These values cannot be used"},refused:function(r,e){return r+': "'+e+'" is not allowed.'},fillIn:["Please fill in the required fields marked with","to view the report."],notFoundTitle:"Page not found",notFound:"There is no page at this address.",chooseInMenu:"Choose a page in the menu.",failedTitle:"This page could not be loaded",failed:"Something went wrong on the server.",tryLater:"Try again later.",errorID:function(r){return"Error ID: "+r+". Please add it when you report this problem."},loadFailedTitle:"The page could not be loaded",notChanged:"The page below has not changed.",tryAgain:"Try again, or reload this page.",noAnswer:"The server did not answer.",tooMany:"Too many requests.",tryIn:function(r){return"Try again in "+r+(r==="1"?" second.":" seconds.")},noReportPage:"The answer is no page of this report.",status:function(r){return"The server answered with HTTP "+r+"."}},Fi={locale:"de-DE",number:function(r){return r.replace(".",",")},sidebar:"Men\xFC und Filter",fold:"Seitenleiste einklappen",unfold:"Seitenleiste \xF6ffnen",openSheet:"Men\xFC und Filter \xF6ffnen",close:"Schlie\xDFen",menu:"Seiten",morePages:"Mehr",filters:"Filter",openFilters:function(r){return"Filter \xF6ffnen"+(r?", "+r+" aktiv":"")},readAt:"Daten gelesen am",chosen:function(r){return r+" gew\xE4hlt"},none:"Keine Auswahl",empty:"leer",choose:"Bitte w\xE4hlen",notListed:"nicht in der Liste",optionsFailed:"Die Optionen konnten nicht geladen werden.",badValue:"Bitte einen g\xFCltigen Wert eingeben.",chooseValue:"Bitte einen Wert w\xE4hlen.",chooseRange:"Bitte einen Bereich w\xE4hlen.",fullRange:"Ganzen Bereich \xFCbernehmen",required:"Pflichtfeld",locked:"hier nicht \xE4nderbar",search:"Suchen",nothingFound:"Nichts gefunden",from:"ab",to:"bis",minimum:"Minimum",maximum:"Maximum",less:"weniger",more:"mehr",activeFilters:"Aktive Filter",remove:function(r){return r+" entfernen"},reset:"Zur\xFCcksetzen",resetAll:"Alle Filter zur\xFCcksetzen",view:"Ansicht",views:{fluent:{name:"Flie\xDFend",label:"Flie\xDFend, alle Seiten untereinander"},paged:{name:"Seiten",label:"Seiten, eine nach der anderen"}},previousPage:"Vorige Seite",nextPage:"N\xE4chste Seite",pageOf:function(r,e){return"Seite "+r+" von "+e},notPrinted:function(r,e){return r+" von "+e+(r===1?" Seiten fehlt hier. Sie war":" Seiten fehlen hier. Sie waren")+" noch nicht gezeichnet. Bitte gleich noch einmal drucken."},loading:function(r){return"L\xE4dt "+(r||"die Seite")+"."},late:"Das dauert l\xE4nger als sonst.",cancel:"Abbrechen",missingTitle:"Es fehlen Angaben",refusedTitle:function(r){return r===1?"Dieser Wert ist nicht m\xF6glich":"Diese Werte sind nicht m\xF6glich"},refused:function(r,e){return r+": \u201E"+e+"\u201C ist nicht erlaubt."},fillIn:["Bitte die Felder mit","ausf\xFCllen, um den Bericht zu sehen."],notFoundTitle:"Seite nicht gefunden",notFound:"Unter dieser Adresse gibt es keine Seite.",chooseInMenu:"Bitte eine Seite im Men\xFC w\xE4hlen.",failedTitle:"Diese Seite konnte nicht geladen werden",failed:"Auf dem Server ist ein Fehler aufgetreten.",tryLater:"Bitte sp\xE4ter noch einmal versuchen.",errorID:function(r){return"Fehler-ID: "+r+". Bitte bei einer Meldung mit angeben."},loadFailedTitle:"Die Seite konnte nicht geladen werden",notChanged:"Die Seite darunter ist unver\xE4ndert.",tryAgain:"Bitte noch einmal versuchen oder diese Seite neu laden.",noAnswer:"Der Server hat nicht geantwortet.",tooMany:"Zu viele Anfragen.",tryIn:function(r){return"Bitte in "+r+(r==="1"?" Sekunde":" Sekunden")+" noch einmal versuchen."},noReportPage:"Die Antwort ist keine Seite dieses Berichts.",status:function(r){return"Der Server hat mit HTTP "+r+" geantwortet."}};function at(r){return r==="de"?Fi:Bi}var q=C`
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
`;var lt=class extends M{static properties={chips:{type:Array},texts:{type:Object}};static styles=[q,C`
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
            <button type="button" aria-label=${this.texts.remove(e.name)} @click=${()=>this._onRemove(e)}>${L.close}</button>`:""}
          </li>`)}
      </ul>
      ${this.chips.some(e=>e.changes)?p`
        <button type="button" class="link" @click=${this._onReset}>${this.texts.reset}</button>`:""}
    `:""}willUpdate(){this._hadFocus=!!this.renderRoot.activeElement}updated(){this._hadFocus&&!this.renderRoot.activeElement&&[...this.renderRoot.querySelectorAll("li button")].at(-1)?.focus()}_onWheel(e){var t=e.currentTarget,i=t.scrollLeft;t.scrollLeft+=e.deltaY,t.scrollLeft!==i&&e.preventDefault()}_onRemove(e){this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e.changes,wait:0},bubbles:!0,composed:!0}))}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-chips",lt);var{I:Fr}=It;var ii=r=>r.strings===void 0;var Ni={},ri=(r,e=Ni)=>r._$AH=e;var he=se(class extends G{constructor(r){if(super(r),r.type!==z.PROPERTY&&r.type!==z.ATTRIBUTE&&r.type!==z.BOOLEAN_ATTRIBUTE)throw Error("The `live` directive is not allowed on child or event bindings");if(!ii(r))throw Error("`live` bindings can only contain a single expression")}render(r){return r}update(r,[e]){if(e===B||e===k)return e;let t=r.element,i=r.name;if(r.type===z.PROPERTY){if(e===t[i])return B}else if(r.type===z.BOOLEAN_ATTRIBUTE){if(!!e===t.hasAttribute(i))return B}else if(r.type===z.ATTRIBUTE&&t.getAttribute(i)===e+"")return B;return ri(r),e}});var ht=!1,ni=[],dt;function ke(){clearTimeout(dt),ht=!1,ni.splice(0).forEach(function(r){r()})}window.addEventListener("pointerdown",function(r){clearTimeout(dt),ht=r.button===0},!0);window.addEventListener("click",ke,!0);window.addEventListener("pointerup",function(){dt=setTimeout(ke,100)},!0);window.addEventListener("pointercancel",ke,!0);window.addEventListener("contextmenu",ke,!0);window.addEventListener("blur",ke);function pt(r){ht?ni.push(r):r()}var si=C`
  bino-picker {
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-height: 0;
  }
  bino-picker ul {
    flex: 1;
    min-height: 0;
    /* room for the focus ring */
    margin: 0 -4px;
    padding: 2px 4px;
    overflow-y: auto;
    overscroll-behavior: contain;
  }
  bino-picker label, bino-picker li button {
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
  bino-picker label:hover, bino-picker li button:hover {
    background: var(--bino-shell-soft);
  }
  bino-picker label span, bino-picker li button span {
    flex: 1;
    min-width: 0;
  }
  bino-picker li button[aria-pressed="true"] {
    font-weight: 600;
  }
  bino-picker input[type="checkbox"] {
    flex: none;
    width: 16px;
    height: 16px;
    margin: 0;
    accent-color: var(--bino-shell-accent);
  }
  bino-picker p {
    margin: 0;
    padding: 4px 8px;
    font-size: 13px;
    color: var(--bino-shell-muted);
  }
  @media (pointer: coarse) {
    bino-picker label, bino-picker li button {
      min-height: 44px;
    }
  }
`,ut=class extends M{static properties={items:{type:Array},values:{type:Array},multiple:{type:Boolean},texts:{type:Object},_search:{state:!0}};constructor(){super(),this._search="",this.addEventListener("keydown",this._onKeydown)}createRenderRoot(){return this}render(){var e=this._found();return p`
      <input type="search" class="field" aria-label=${this.texts.search} placeholder=${this.texts.search} autocomplete="off"
        .value=${he(this._search)} @input=${t=>{this._search=t.target.value}}>
      <ul>${e.map(t=>p`<li>${this._renderItem(t,this.values.includes(t.value))}</li>`)}</ul>
      ${e.length?"":p`<p role="status">${this.texts.nothingFound}</p>`}
    `}_found(){var e=this._search.trim().toLocaleLowerCase();return this.items.filter(function(t){return t.label.toLocaleLowerCase().includes(e)})}_renderItem(e,t){return this.multiple?p`<label><input type="checkbox" value=${e.value} .checked=${he(t)} @change=${()=>this._pick(e)}><span>${e.label}</span></label>`:p`<button type="button" value=${e.value} aria-pressed=${t?"true":"false"} @click=${()=>this._pick(e)}>
      <span>${e.label}</span>${t?L.check:""}</button>`}_pick(e){this.dispatchEvent(new CustomEvent("pick",{detail:e.value}))}_onKeydown(e){if(e.key==="ArrowDown"||e.key==="ArrowUp"){e.preventDefault();var t=Array.from(this.querySelectorAll("input, li button")),i=t.indexOf(e.target);t[Math.max(0,Math.min(i+(e.key==="ArrowDown"?1:-1),t.length-1))].focus()}else e.key==="Enter"&&e.target.type==="search"&&this._search.trim()&&this._found().length&&(e.preventDefault(),this._pick(this._found()[0]))}};customElements.define("bino-picker",ut);var de=8,ct=class extends M{static properties={open:{type:Boolean,reflect:!0},label:{type:String},dock:{type:Boolean,reflect:!0}};static styles=[q,C`
    :host {
      display: block;
    }
    #box {
      position: fixed;
      z-index: 1;
      display: flex;
      flex-direction: column;
      overflow: hidden;
      border: 1px solid var(--bino-shell-line);
      border-radius: 12px;
      background: var(--bino-shell-background);
      box-shadow: 0 12px 34px rgb(0 0 0 / 0.22);
      animation: grow 0.18s cubic-bezier(0.16, 1, 0.3, 1);
    }
    :host([dock]) #box {
      width: 330px;
      border-radius: 16px;
      box-shadow: 0 14px 40px rgb(0 0 0 / 0.4);
    }
    #box:focus-visible {
      outline: none; /* the box itself has the focus only when it opens */
    }
    @keyframes grow {
      from { opacity: 0; transform: scale(0.9); }
    }
    #box ::slotted(*) {
      position: relative; /* a hidden text scrolls with it */
      min-height: 0;
      overflow: hidden auto;
      overscroll-behavior: contain;
    }
    @media (prefers-reduced-motion: reduce) {
      #box {
        animation: none;
      }
    }
  `];constructor(){super(),this.open=!1,this._follow=this._follow.bind(this),this._onPointerdown=this._onPointerdown.bind(this),this.addEventListener("keydown",this._onKeydown),this.addEventListener("focusout",this._onFocusout)}disconnectedCallback(){super.disconnectedCallback(),this._setOpen(!1)}render(){return p`
      <slot name="button" @click=${this._onClick}></slot>
      <div id="box" role="dialog" aria-label=${this.label} tabindex="-1" ?hidden=${!this.open}><slot></slot></div>`}get _button(){return this.querySelector(':scope > [slot="button"]')}updated(){this._button.setAttribute("aria-haspopup","dialog"),this._button.setAttribute("aria-expanded",this.open?"true":"false"),this.open&&this._place()}_setOpen(e){this.open!==e&&(this.open=e,document[e?"addEventListener":"removeEventListener"]("pointerdown",this._onPointerdown,!0),e?this._frame=requestAnimationFrame(this._follow):cancelAnimationFrame(this._frame),this.dispatchEvent(new CustomEvent("toggle")))}close(){this.open&&this._hasFocus()&&ae()&&this._button.focus(),this._setOpen(!1)}_hasFocus(){for(var e=De();e;e=e.parentNode||e.host)if(e===this)return!0;return!1}async _onClick(){if(this.open){this.close();return}if(this._setOpen(!0),await new Promise(function(i){setTimeout(i,0)}),!!this.open){var e=window.matchMedia("(pointer: coarse)").matches,t=this.querySelector(":scope > :not([slot])");(!e&&ot(t.shadowRoot||t)||this.renderRoot.getElementById("box")).focus()}}_follow(){this._frame=requestAnimationFrame(this._follow),this._place()}_place(){var e=this._button.getBoundingClientRect();if(!e.width){this._setOpen(!1);return}var t=this.renderRoot.getElementById("box"),i=this.dock?17:de,n=window.innerHeight-e.bottom-i-de,s=e.top-i-de,o=n>=Math.min(300,s);t.style.minWidth=e.width+"px",t.style.maxWidth=window.innerWidth-2*de+"px";var d=Math.max(de,Math.min(e.left,window.innerWidth-t.offsetWidth-de));Object.assign(t.style,{left:d+"px",maxHeight:Math.min(o?n:s,this.dock?1/0:480)+"px",top:o?e.bottom+i+"px":"auto",bottom:o?"auto":window.innerHeight-e.top+i+"px",transformOrigin:e.left+e.width/2-d+"px "+(o?"0":"100%")})}_onPointerdown(e){e.composedPath().includes(this)||this.close()}_onFocusout(e){e.relatedTarget&&!this.contains(e.relatedTarget)&&this._setOpen(!1)}_onKeydown(e){!this.open||e.key!=="Escape"||(e.stopPropagation(),this.close())}};customElements.define("bino-popup",ct);var Ui=6,Hi=20,Ii=2,oi=document.createElement("canvas").getContext("2d"),ft=class extends M{static properties={param:{type:Object},state:{type:Object},epoch:{type:Number},inRow:{type:Boolean,reflect:!0,attribute:"in-row"},hasChips:{type:Boolean},texts:{type:Object},_halfTyped:{state:!0},_isOpen:{state:!0}};static styles=[q,si,C`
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
      display: flex;
      flex-direction: column;
      contain: inline-size; /* as wide as the button, however long an option is */
      min-width: 240px;
      padding: 10px;
    }
    :host([in-row]) .popup {
      min-width: 270px;
      padding: 14px;
    }
    :host([in-row]) .popup > .link {
      align-self: start;
    }
    :host([in-row]) .picker {
      width: auto;
      white-space: nowrap;
    }
    /* The label is cut before the value is. */
    :host([in-row]) .picker > span {
      display: flex;
      max-width: 270px;
    }
    :host([in-row]) .picker span span, :host([in-row]) .picker b {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([in-row]) .picker b {
      flex: none;
      max-width: 170px;
      margin-left: 0.3em;
    }
    :host([in-row]) .picker.fixed {
      padding: 5px 2px;
      border-color: transparent;
    }
    :host([in-row]) .picker.fixed b {
      font-weight: 400;
      color: inherit;
    }
    :host([in-row]) .picker:hover, :host([in-row]) .picker[aria-expanded="true"] {
      border-color: var(--bino-shell-focus);
    }
    :host([in-row]) .picker.error {
      border-color: var(--bino-shell-error);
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
      .pills button, .segments button, .picker, :host([in-row]) .picker {
        min-height: 44px;
      }
      .fields .icon-button {
        width: 44px;
        height: 44px;
      }
    }
  `];constructor(){super(),this._typed=new Map,this._halfTyped=!1,this._isOpen=!1}willUpdate(e){e.has("epoch")&&(this._forgetTyped(),this._close())}_forgetTyped(){this._typed.clear(),this._halfTyped=!1,this.renderRoot.querySelectorAll("input").forEach(function(e){e.validity.badInput&&(e.value="")})}_close(){this.renderRoot.querySelector("bino-popup")?.close()}render(){var{param:e,state:t,texts:i}=this,n="param-"+e.name,s=this._typed.size>0,o=this._halfTyped?i.badValue:s?"":t.refused?t.refused.reason:t.missing?e.type==="select"?i.chooseValue:$e(e)?i.chooseRange:i.badValue:"",d=[e.description?n+"-desc":"",e.optionsFailed?n+"-options":"",o?n+"-error":""].filter(Boolean).join(" ")||k,a={id:n,label:Ae(e),describedBy:d,invalid:!!o},v=p`
      ${t.fixed?this._renderLocked(a):this._renderControl(a)}
      ${e.optionsFailed?p`<p class="note error" id="${n}-options">${i.optionsFailed}</p>`:""}
      ${o?p`<p class="note error" id="${n}-error">${o}</p>`:""}
    `;return this.inRow?this._renderPopup({...a,id:n+"-button"},t.missing?i.choose:t.values.length>Ii?String(t.values.length):te(e,t.values,t.max,i),v):v}_renderPopup({id:e,label:t,describedBy:i,invalid:n},s,o){var{param:d,state:a,texts:v}=this,_=d.required&&!a.fixed;return p`
      <bino-popup .label=${t} @toggle=${f=>{this._isOpen=f.target.open}}>
        <button slot="button" type="button" class="picker ${a.fixed?"fixed":""} ${n||d.optionsFailed?"error":""}" id=${e} aria-describedby=${i}
          title=${this.inRow?t+": "+s:k}>
          ${a.fixed?L.lock:""}<span><span>${t}</span>${_?p`<i class="required" aria-hidden="true">*</i><i class="hidden-text"> (${v.required})</i>`:""}: <b>${s}</b>${a.fixed?p`<i class="hidden-text"> (${v.locked})</i>`:""}</span>${L.down}
        </button>
        <div class="popup">${o}</div>
      </bino-popup>`}_renderLabel({id:e,label:t},i,n){var s=p`${t}${this.param.required&&!this.state.fixed?p`<span class="required" aria-hidden="true">*</span>`:""}${this.param.required&&!this.state.fixed&&this.param.type==="select"?p`<span class="hidden-text"> (${this.texts.required})</span>`:""}`;return p`
      <div class="label">
        ${n?p`<label for=${n}>${s}</label>`:p`<span id="${e}-label">${s}</span>`}
        ${i?p`<span class="side">${i}</span>`:""}
      </div>
      ${this._renderDescription(e)}`}_renderDescription(e){return this.param.description?p`<p class="note" id="${e}-desc">${this.param.description}</p>`:""}_renderLocked(e){var{param:t,state:i,texts:n}=this;return p`
      ${this._renderLabel(e)}
      <p class="locked" id=${e.id}>${L.lock}<span>${te(t,i.values,i.max,n)} (${n.locked})</span></p>`}_renderControl(e){var{param:t,state:i}=this,n=t.options||{};switch(t.type){case"select":return this._renderSelect(e);case"number_range":return $e(t)?this._renderSliders(e):this._renderRange(e,n);case"number":return p`
          ${this._renderLabel(e,"",e.id)}
          <div class="fields">
            ${this._renderStep(e,-1,n.min)}
            ${this._renderField(e,"number",t.name,i.values[0],n)}
            ${this._renderStep(e,1,n.max)}
          </div>`;default:{var s=t.type==="date"?"date":t.type==="date_time"?"datetime-local":"text";return p`
          ${this._renderLabel(e,"",e.id)}
          ${this._renderField(e,s,t.name,i.values[0],n)}`}}}_renderField(e,t,i,n,s){return p`<input type=${t} class="field" id=${e.id} name=${i} aria-label=${e.name||k}
      .value=${he(this._typed.get(i)??(n||""))}
      placeholder=${this.param.default??""} min=${s.min??k} max=${s.max??k} step=${s.step??k}
      aria-required=${this.param.required&&i===this.param.name?"true":k} aria-invalid=${e.invalid?"true":"false"}
      aria-describedby=${e.describedBy} autocomplete="off"
      @input=${this._onType} @change=${({target:o})=>pt(()=>this._send(o,!1))} @blur=${({target:o})=>pt(()=>this._send(o,!0))} @keydown=${this._onKeydown}>`}_renderStep({label:e},t,i){var{param:n,state:s,texts:o}=this,d=parseFloat(this._typed.get(n.name)??s.values[0]);return p`<button type="button" class="icon-button" tabindex="-1" aria-label="${e}: ${t<0?o.less:o.more}"
      aria-disabled=${i!==void 0&&d*t>=i*t?"true":"false"} @click=${()=>this._onStep(t)}>
      ${t<0?L.less:L.more}</button>`}_renderRange(e,t){var{param:i,state:n,texts:s}=this,o=e.invalid&&!!n.refused&&n.refused.value!==n.values[0],d=e.invalid&&!(o&&n.refused.value===n.max),a=(v,_,f)=>({...e,id:v,name:e.label+" "+_,invalid:f});return p`
      ${this._renderLabel(e,"",e.id)}
      <div class="fields">
        ${this._renderField(a(e.id,s.minimum,d),"number",i.name,n.values[0],t)}
        <span>${s.to}</span>
        ${this._renderField(a(e.id+"-max",s.maximum,o),"number",i.name+"_max",n.max,t)}
      </div>`}_renderSliders(e){var{param:t,state:i,texts:n}=this,{min:s,max:o,step:d}=t.options,[a,v]=je(t,this._typed.get(t.name)??i.values[0],this._typed.get(t.name+"_max")??i.max),_=c=>o>s?(c-s)/(o-s)*100:0,f=(c,S,A,P,T)=>p`
      <input type="range" id=${c} name=${S} class=${T?"above":""} aria-label="${e.label} ${P}"
        min=${s} max=${o} step=${d??1} .value=${he(String(A))}
        aria-describedby=${e.describedBy} @input=${this._onSlide} @change=${this._onSlid}>`;return p`
      ${this._renderLabel(e,n.number(String(a))+" "+n.to+" "+n.number(String(v)),e.id)}
      <div class="sliders" style="--from: ${_(a)}%; --rest: ${100-_(v)}%">
        ${f(e.id,t.name,a,n.minimum,_(a)>50)}
        ${f(e.id+"-max",t.name+"_max",v,n.maximum,!1)}
      </div>
      ${i.missing&&!this._typed.size?p`
        <button type="button" class="link" @click=${this._onFullRange}>${n.fullRange}</button>`:""}
      ${!this.hasChips&&i.isSent&&!t.required?p`
        <button type="button" class="link" @click=${this._onNoRange}>${n.reset}</button>`:""}`}_renderSelect(e){var{param:t,state:i,texts:n}=this,s=Ve(t,i.values,n),o=!i.values.length,d=t.required&&!t.multiple?n.choose:te(t,[],"",n),a=c=>o?c.value==="":i.values.includes(c.value);if(s.length<=Ui&&s.every(c=>c.label.length<=Hi)){var v=!t.multiple&&s.length>1&&s.length*(this._widthOf(s)+16)<=232,_=s.findIndex(a);return p`
        ${this._renderLabel(e,o&&_<0?d:t.multiple?n.chosen(i.values.length):"")}
        <div id=${e.id} class=${v?"segments":"pills"} role="group" aria-labelledby="${e.id}-label" aria-describedby=${e.describedBy}
          style="--count: ${s.length}; --at: ${_}">
          ${v&&_>=0?p`<span class="marker"></span>`:""}
          ${s.map(c=>p`<button type="button" value=${c.value} aria-pressed=${a(c)?"true":"false"}
            @click=${()=>this._onPick(c.value,!0)}>${c.label}</button>`)}
        </div>`}this._canBeNone()&&!t.multiple&&!s.some(c=>c.value==="")&&s.unshift({value:"",label:n.none});var f=this._isOpen?p`
      <bino-picker .items=${s} .values=${o?[""]:i.values} .multiple=${!!t.multiple} .texts=${n}
        @pick=${c=>this._onPick(c.detail)}></bino-picker>`:"";return this.inRow?p`${this._renderLabel(e,t.multiple?o?d:n.chosen(i.values.length):"")}${f}`:p`
      ${this._renderDescription(e.id)}
      ${this._renderPopup(e,o?d:t.multiple?String(i.values.length):te(t,i.values,"",n),f)}`}_widthOf(e){var{fontSize:t,fontFamily:i}=getComputedStyle(this);return oi.font="600 "+t+" "+i,Math.max(...e.map(n=>oi.measureText(n.label).width))}_canBeNone(){return!this.param.required&&!this.param.default}_onPick(e,t){var{param:i,state:n,texts:s}=this,o=n.values.filter(v=>v!==e),d=o.length<n.values.length,a;if(i.multiple)a=Ve(i,d?o:o.concat(e),s).map(v=>v.value).filter(v=>v===e?!d:o.includes(v));else{if(this._close(),d&&!(t&&this._canBeNone()))return;a=d||!e?[]:[e]}!a.length&&i.allowEmpty&&(i.multiple||i.default)&&(a=[""]),this._change({[i.name]:a},i.multiple?400:0)}_onType(e){this._typed.set(e.target.name,e.target.value),this._halfTyped=!1,this.requestUpdate()}_onKeydown(e){if(e.key==="Enter"&&!e.isComposing){if(this._send(e.target,!0),!this._isOpen||e.target.validity.badInput)return;e.preventDefault(),this._close()}else e.key==="Escape"&&this._isOpen&&(this._forgetTyped(),this.requestUpdate())}_send(e,t){var{name:i,value:n,type:s,validity:o}=e;if(!(!this._typed.has(i)&&!o.badInput)){if(o.badInput){this._halfTyped=t;return}if(!(!t&&s.startsWith("date")&&n&&n<"1000")){this._typed.delete(i),this.requestUpdate(),n=n.trim();var d=(i===this.param.name?this.state.values[0]:this.state.max)||"";n!==d&&this._change({[i]:n?[n]:null},0)}}}_onStep(e){var t=this.renderRoot.getElementById("param-"+this.param.name);e<0?t.stepDown():t.stepUp(),this._typed.set(t.name,t.value),this._send(t,!0)}_onSlide(e){var[t,i]=this.renderRoot.querySelectorAll(".sliders input");parseFloat(t.value)>parseFloat(i.value)&&(e.target===t?t.value=i.value:i.value=t.value),this._typed.set(t.name,t.value),this._typed.set(i.name,i.value),this.requestUpdate()}_onFullRange(){this._onSlide({}),this.renderRoot.querySelector(".sliders input").focus(),this._onSlid()}_onNoRange(){this.renderRoot.querySelector(".sliders input").focus(),this._change(Object.fromEntries(H(this.param).map(e=>[e,null])),0)}_onSlid(){var e=Object.fromEntries(Array.from(this._typed,([t,i])=>[t,[i]]));this._typed.clear(),this._change(e,0)}_change(e,t){var{param:i,state:n}=this,s=we(H(i),"",e);this.state={...n,values:i.name in e?ie(i,s):n.values,max:i.name+"_max"in e?le(i,s):n.max,isSent:!!s,refused:null},this.dispatchEvent(new CustomEvent("bino-change",{detail:{changes:e,wait:t},bubbles:!0,composed:!0}))}};customElements.define("bino-filter",ft);var mt=class extends M{static properties={params:{type:Array},query:{type:String},pageQuery:{type:String},invalid:{type:Array},fixed:{type:Object},canReset:{type:Boolean},hasChips:{type:Boolean},epoch:{type:Number},row:{type:Boolean,reflect:!0},texts:{type:Object}};static styles=[q,C`
    :host {
      display: block;
    }
    bino-filter + bino-filter {
      margin-top: 16px;
    }
    .link {
      margin-top: 10px;
    }
    :host([row]) {
      display: flex;
      flex-wrap: wrap;
      gap: 8px 10px;
      align-items: center;
    }
    :host([row]) > div {
      display: contents;
    }
    :host([row]) :is(bino-filter, .link) {
      margin-top: 0;
    }
  `];render(){return p`
      <div role="group" aria-label=${this.texts.filters}>
        ${this.params.map(e=>p`
          <bino-filter .param=${e} .state=${this._stateOf(e)} .epoch=${this.epoch} .inRow=${this.row} .hasChips=${this.hasChips} .texts=${this.texts}></bino-filter>`)}
      </div>
      ${this.canReset?p`<button type="button" class="link" @click=${this._onReset}>${this.texts.resetAll}</button>`:""}
    `}_stateOf(e){var t=this.fixed[e.name];if(t)return{fixed:!0,values:t.filter(Boolean),max:this.fixed[e.name+"_max"]?.[0]||""};var i=j(this.query,H(e))===j(this.pageQuery,H(e));return{values:ie(e,this.query),max:le(e,this.query),isSent:!!j(this.query,H(e)),missing:ye(e,this.query),refused:i&&this.invalid.find(n=>n.name===e.name)}}_onReset(){this.dispatchEvent(new CustomEvent("bino-reset",{bubbles:!0,composed:!0}))}};customElements.define("bino-filters",mt);var Se=class extends G{constructor(e){if(super(e),this.it=k,e.type!==z.CHILD)throw Error(this.constructor.directiveName+"() can only be used in child bindings")}render(e){if(e===k||e==null)return this._t=void 0,this.it=e;if(e===B)return e;if(typeof e!="string")throw Error(this.constructor.directiveName+"() called with a non-string value");if(e===this.it)return this._t;this.it=e;let t=[e];return t.raw=t,this._t={_$litType$:this.constructor.resultType,strings:t,values:[]}}};Se.directiveName="unsafeHTML",Se.resultType=1;var ai=se(Se);var gt=class extends M{static properties={markup:{type:String},line:{type:Boolean,reflect:!0}};static styles=[q,C`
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
    :host([line]) {
      display: flex;
      flex-wrap: wrap;
      font-size: 13px;
      gap: 4px 16px;
      align-items: center;
    }
    :host([line]) > * {
      flex: none;
      max-width: 100%;
    }
    :host([line]) a {
      padding: 5px 0;
    }
    :host([line]) small {
      display: inline;
      margin-left: 6px;
    }
    :host([line]) :is(ul, ol) {
      display: flex;
      flex-wrap: inherit;
      gap: 4px 16px;
      padding: 0;
      list-style: none;
    }
    :host([line]) :is(ul, ol, blockquote) {
      margin: 0;
    }
    :host([line]) img {
      width: auto;
      max-height: 24px;
    }
    :host([line][place="header"]) {
      flex-wrap: nowrap;
      max-height: 40px;
      font-size: 17px;
      white-space: nowrap;
      /* room for the focus ring */
      margin: -3px;
      padding: 3px;
      overflow: hidden;
    }
    :host([line][place="header"]) > * {
      flex: 0 1 auto;
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([line][place="header"]) img {
      max-height: none;
    }
    :host([line]) .logo {
      flex-wrap: nowrap;
    }
    :host([line]) .logo > span {
      flex: 0 1 auto;
      overflow: hidden;
      text-overflow: ellipsis;
    }
    :host([line]) .logo > :not(span) {
      flex: none;
    }
  `];render(){return ai(this.markup||"")}updated(){this.line&&this.renderRoot.querySelectorAll("br").forEach(function(e){e.replaceWith("\u2002")}),this.getAttribute("place")==="header"&&this.renderRoot.querySelectorAll("p").forEach(function(e){if(!(e.childNodes.length<2||!e.firstChild.matches?.("img, a:has(> img)"))){var t=document.createElement("span");t.append(...[...e.childNodes].slice(1)),e.append(t),e.classList.add("logo")}}),this.renderRoot.querySelectorAll("a[href]").forEach(function(e){var t=document.createElement("a");t.href=e.getAttribute("href"),!(!t.protocol.startsWith("http")||t.origin===window.location.origin)&&(e.setAttribute("target","_blank"),e.setAttribute("rel",((e.getAttribute("rel")||"")+" noopener").trim()))})}};customElements.define("bino-markup",gt);var Ee=4;function Di(r){var e=r.split(/[^\p{L}\p{N}]+/u).filter(Boolean);return e.length>1?e[0][0]+e[1][0]:(e[0]||r).slice(0,2)}function li(r){var e=[];return r.forEach(function(t){var i=e.at(-1);i&&i.title===t.group?i.entries.push(t):e.push({title:t.group,entries:[t]})}),e}var bt=class extends M{static properties={entries:{type:Array},current:{type:Object},loading:{type:Boolean},query:{type:String},folded:{type:Boolean,reflect:!0},tabs:{type:Boolean,reflect:!0},texts:{type:Object},_tip:{state:!0},_rest:{state:!0}};static styles=[q,C`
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
    .tabs {
      display: flex;
      gap: ${Ee}px;
    }
    .tabs > li {
      flex: none;
    }
    .tab {
      position: relative;
      display: flex;
      gap: 6px;
      align-items: center;
      max-width: 240px;
      height: 38px;
      min-height: 0;
      margin: 0;
      padding: 0 14px;
      border-radius: 8px;
      color: var(--bino-shell-muted);
      font-weight: 550;
      white-space: nowrap;
      transition: color 0.18s;
    }
    .tab:is(:hover, [aria-current], [aria-expanded="true"]) {
      background: none;
      color: var(--bino-shell-text);
    }
    .tab[aria-current] {
      max-width: min(320px, var(--room)); /* nothing else says which page is open */
      font-weight: 550; /* a bold one would move the others */
    }
    .tab span {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    .tab .title {
      flex: 0 1 auto;
    }
    .tab .group-name {
      flex: 0 100000 auto; /* it goes before the title does. With less the title loses a letter */
      min-width: 2em;
    }
    .tab .icon {
      width: 14px;
      height: 14px;
    }
    .tab .spinner {
      width: 14px;
      height: 14px;
    }
    a.tab .spinner {
      position: absolute;
      right: 2px;
      width: 10px;
      height: 10px;
    }
    .links {
      width: max-content;
      min-width: 220px;
      max-width: 320px;
      padding: 10px 20px;
    }
    .links a[aria-current] {
      background: var(--bino-shell-soft);
    }
    @media (pointer: coarse) {
      a {
        min-height: 44px;
      }
      .tab {
        height: 44px;
      }
    }
  `];constructor(){super(),this.entries=[],this._tip=null,this._rest=[],this._resize=new ResizeObserver(this._layout.bind(this))}render(){return p`
      <nav aria-label=${this.texts.menu} @keydown=${this._onKeydown}>
        <span id="marker"></span>
        ${this.tabs?this._renderTabs():this._renderGroups(this.entries)}
      </nav>
      ${this.folded&&this._tip?p`<span id="tip" aria-hidden="true" style=${Ie(this._tip.place)}>${this._tip.title}</span>`:""}
    `}_renderGroups(e){return li(e).map(t=>p`
      <div class="group">
        ${t.title?p`<h2>${t.title}</h2>`:""}
        <ul>${t.entries.map(i=>p`<li>${this._renderLink(i)}</li>`)}</ul>
      </div>`)}_renderTabs(){return p`
      <ul class="tabs">
        ${this._tabGroups().map(e=>p`<li>${e.title?this._renderGroupTab(e):this._renderLink(e.entries[0],!0)}</li>`)}
        <li>${this._renderPopup(this.texts.morePages,k,!1,!1,p`<span>${this.texts.morePages}</span>${L.down}`,this._renderGroups(this._rest))}</li>
      </ul>`}_tabGroups(){return li(this.entries).flatMap(function(e){return e.title?[e]:e.entries.map(function(t){return{entries:[t]}})})}_renderGroupTab(e){var t=e.entries.includes(this.current)&&this.current,i=t?e.title+": "+t.title:e.title,n=!!t&&this.loading;return this._renderPopup(e.title,i,!!t,n,p`
      ${t?p`<span class="group-name">${e.title}:</span><span class="title">${t.title}</span>`:p`<span class="title">${e.title}</span>`}
      ${n?p`<span class="spinner"></span>`:L.down}`,p`<ul>${e.entries.map(s=>p`<li>${this._renderLink(s)}</li>`)}</ul>`)}_renderPopup(e,t,i,n,s,o){return p`
      <bino-popup .label=${e}>
        <button slot="button" type="button" class="tab" title=${t}
          aria-current=${i?"true":k} aria-busy=${n?"true":k}>${s}</button>
        <div class="links" @click=${this._onLinkClick}>${o}</div>
      </bino-popup>`}_onLinkClick(e){e.target.closest("a")&&e.currentTarget.closest("bino-popup").close()}_renderLink(e,t){var i=e===this.current,n=i&&this.loading,s=j(this.query,e.params||[]),o=a=>this._showTip(a.currentTarget,e.title),d=()=>{this._tip=null};return p`
      <a class=${t?"tab":k} href=${e.path+(s?"?"+s:"")}
        aria-current=${i?"page":k} aria-busy=${n?"true":k} title=${t?e.title:k}
        @pointerenter=${o} @pointerleave=${d} @focus=${o} @blur=${d}>
        <span class="initials" aria-hidden="true">${Di(e.title)}</span>
        <span class="title ${this.folded?"hidden-text":""}">${e.title}</span>
        ${n?p`<span class="spinner"></span>`:""}
      </a>`}firstUpdated(){this._resize.observe(this.renderRoot.querySelector("nav"))}updated(){this._layout()}_layout(){this.tabs&&this._fitTabs(),this._placeMarker()}_fitTabs(){var e=this.renderRoot.querySelector(".tabs"),t=Array.from(e.children);t.forEach(function(f){f.hidden=!1}),e.style.setProperty("--room",e.clientWidth-t.at(-1).offsetWidth-Ee+"px");var i=t.map(function(f){return Math.ceil(f.getBoundingClientRect().width)+Ee}),n=t.pop(),s=e.clientWidth+Ee-i.pop(),o=t.findIndex(function(f){return f.querySelector(".tab[aria-current]")}),d=i.reduce(function(f,c){return f+c},0)<=e.clientWidth+Ee;o>=0&&(s-=i[o]);var a=!1;t.forEach(function(f,c){d||c===o||(a||=i[c]>s,s-=i[c],f.hidden=a)}),n.hidden=d;var v=this._tabGroups().filter(function(f,c){return t[c].hidden}).flatMap(function(f){return f.entries});(v.length!==this._rest.length||v.some((f,c)=>f!==this._rest[c]))&&(this._rest=v);var _=this.renderRoot.activeElement;_&&!_.offsetHeight&&ae()&&this.focusCurrent()}focusCurrent(){var e=Array.from(this.renderRoot.querySelectorAll("a, .tab")).filter(function(i){return i.offsetHeight}),t=e.find(function(i){return i.hasAttribute("aria-current")})||e[0];return t?.focus({preventScroll:!0}),!!t}_placeMarker(){var e=this.renderRoot.getElementById("marker"),t=this.renderRoot.querySelector(this.tabs?".tab[aria-current]":"a[aria-current]");e.hidden=!t||!t.offsetHeight,!e.hidden&&(e.style.left=t.offsetLeft+"px",e.style.top=t.offsetTop+"px",e.style.width=t.offsetWidth+"px",e.style.height=t.offsetHeight+"px",e.offsetTop,e.classList.add("placed"))}_showTip(e,t){var i=e.getBoundingClientRect();this._tip={title:t,place:{left:i.right+16+"px",top:i.top+i.height/2+"px"}}}_onKeydown(e){e.key==="Escape"&&(this._tip=null)}};customElements.define("bino-menu",bt);var vt=class extends M{static properties={at:{type:Number},count:{type:Number},locked:{type:Boolean},texts:{type:Object}};static styles=[q,C`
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
      ${this._renderButton(-1,L.previous,this.texts.previousPage,this.at>0)}
      <p role="status" aria-live="polite">${this.texts.pageOf(this.at+1,this.count)}</p>
      ${this._renderButton(1,L.next,this.texts.nextPage,this.at<this.count-1)}
    `}_renderButton(e,t,i,n){return p`<button type="button" class="icon-button" title=${i} aria-label=${i}
      aria-disabled=${n&&!this.locked?"false":"true"} @click=${()=>this._onClick(e)}>${t}</button>`}_onClick(e){this.dispatchEvent(new CustomEvent("bino-turn",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-pager",vt);var _t=class extends M{static properties={text:{type:String},late:{type:Boolean},texts:{type:Object}};static styles=[q,C`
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
    `}_onCancel(){this.dispatchEvent(new CustomEvent("bino-cancel",{bubbles:!0,composed:!0}))}};customElements.define("bino-status",_t);var hi=["fluent","paged"],xt=class extends M{static properties={view:{type:String},small:{type:Boolean},texts:{type:Object}};static styles=[q,C`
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
      <div role="group" aria-label=${this.texts.view} style="--at: ${hi.indexOf(this.view)}">
        <span class="marker"></span>
        ${hi.map(e=>p`<button type="button" value=${e} title=${this.texts.views[e].label} aria-label=${this.texts.views[e].label}
          aria-pressed=${e===this.view?"true":"false"} @click=${()=>this._onClick(e)}>${L[e]}${this.small?"":p`<span>${this.texts.views[e].name}</span>`}</button>`)}
      </div>
    `}firstUpdated(){new ResizeObserver(()=>this._hideNames()).observe(this)}_hideNames(){var e=this.renderRoot.querySelector("div");e.classList.remove("tight");var t=Array.from(e.querySelectorAll("button span"));e.classList.toggle("tight",t.some(i=>i.offsetTop>=i.parentElement.clientHeight))}updated(e){this._hideNames(),!(!e.get("view")||window.matchMedia("(prefers-reduced-motion: reduce)").matches)&&this.renderRoot.querySelector(".marker").animate([{scale:"1 1"},{scale:"1.14 0.78",offset:.4},{scale:"1 1"}],{duration:280,easing:"ease-out"})}_onClick(e){e!==this.view&&this.dispatchEvent(new CustomEvent("bino-view",{detail:e,bubbles:!0,composed:!0}))}};customElements.define("bino-view-switch",xt);var O=window.__binoServeConfig||{},Te=O.menu||[],U=O.queryParams||[],We=O.missingParams||[],re=O.invalidParams||[],pe=O.fixedParams||{},I=O.currentPath||"/",bi=O.currentURL||"/",ue=O.readAt,Ke=O.initialContextBase64||"",w=at(document.documentElement.lang),di="bino-serve-folded",pi="bino-serve-view:"+O.id,ui=!!O.shell?.viewSwitch,zi=1.7,ji={ArrowLeft:-1,ArrowUp:-1,PageUp:-1,Home:-1/0,ArrowRight:1,ArrowDown:1,PageDown:1,End:1/0},Vi='#side, bino-popup[open], bino-filters, input, textarea, select, [contenteditable], [role="menu"], [role="listbox"], [role="slider"]';function Y(){return window.location.pathname+window.location.search}function Re(r){return new URL(r,window.location.origin).pathname}function ce(r){return Te.find(function(e){return Re(e.path)===Re(r)})}function wt(r,e){return e?r+"?"+e:r}function Wi(r){var e=document.createElement("p");return e.textContent=r,e.outerHTML}function ci(r){try{return window.localStorage.getItem(r)}catch{return null}}function fi(r,e){try{window.localStorage.setItem(r,e)}catch{}}function mi(r){return new DOMParser().parseFromString(zt(r),"text/html").querySelector("bn-context")}function gi(r){return r.composedPath().some(function(e){return e.matches?.(Vi)})}function Ge(r){return new Promise(function(e){setTimeout(e,r)})}function Pe(r,e,t){return Object.assign(new Error(r),{help:e,id:t})}async function vi(r,e){try{var t=await fetch(r,{headers:{"X-Requested-With":"bino-serve"},signal:e});return{response:t,text:await t.text()}}catch{throw Pe(w.noAnswer)}}async function Ki(r,e){await Promise.all(Array.from(r.querySelectorAll("bn-dataset[src], bn-datasource[src]"),async function(t){var i=await vi(t.getAttribute("src"),e);i.response.ok&&(t.textContent=i.text,t.removeAttribute("src"))}))}var yt=class extends M{static properties={narrow:{type:Boolean,reflect:!0},topbar:{type:Boolean,reflect:!0},stage:{type:Boolean,reflect:!0},folded:{type:Boolean,reflect:!0},sheetOpen:{type:Boolean,reflect:!0,attribute:"sheet-open"},chromeless:{type:Boolean,reflect:!0},_path:{state:!0},_query:{state:!0},_epoch:{state:!0},_loading:{state:!0},_busy:{state:!0},_covered:{state:!0},_loadingText:{state:!0},_late:{state:!0}};static styles=[q,C`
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
    :host([topbar]) {
      grid: 'top' auto 'content' minmax(0, 1fr) 'foot' auto / minmax(0, 1fr);
    }
    :host([chromeless]) {
      grid: 'content' minmax(0, 1fr) / minmax(0, 1fr);
    }
    :host([stage]) {
      grid: 'content' minmax(0, 1fr) 'dock' auto / minmax(0, 1fr);
    }
    :host([chromeless]) :is(#side, #bar, #top, #foot) {
      display: none;
    }
    #side, #bar, #top, #foot, #dock, #pager, bino-status {
      font: 15px/1.45 var(--bino-font-sans);
    }
    #side, #bar, #top, #foot, #dock, #pager {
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
    :is(#middle, .menu) > * {
      padding: 14px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #read-at {
      margin: 0;
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #side #footer {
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
    #top {
      grid-area: top;
      z-index: 13; /* its menus open over the report and over a message */
      min-width: 0;
      border-bottom: 1px solid var(--bino-shell-line);
      padding: env(safe-area-inset-top, 0px) env(safe-area-inset-right, 0px) 0 env(safe-area-inset-left, 0px);
    }
    #routes {
      display: flex;
      gap: 10px 16px;
      align-items: center;
      min-height: 52px;
      padding: 8px 16px;
    }
    #routes bino-markup {
      flex: none;
      max-width: 35%;
    }
    #routes bino-menu {
      flex: 1;
      min-width: 0;
    }
    #routes #view {
      flex: none;
    }
    #top bino-filters {
      max-height: 40vh;
      overflow: hidden auto;
      padding: 8px 16px;
      border-top: 1px solid var(--bino-shell-line);
    }
    #foot {
      grid-area: foot;
      display: flex;
      gap: 4px 24px;
      align-items: center;
      padding: 9px 20px calc(9px + env(safe-area-inset-bottom, 0px));
      border-top: 1px solid var(--bino-shell-line);
      font-size: 13px;
      color: var(--bino-shell-muted);
    }
    #foot bino-markup {
      flex: 1;
      min-width: 0;
    }
    #foot #read-at {
      flex: none;
      margin-left: auto;
    }
    /* In a row of its own, so that it never covers the page or a message. */
    #dock {
      grid-area: dock;
      justify-self: center;
      z-index: 13; /* its menus open over the report and over a message */
      display: flex;
      gap: 4px;
      align-items: center;
      max-width: calc(100% - 20px);
      margin: 0 10px calc(18px + env(safe-area-inset-bottom, 0px));
      padding: 6px;
      border: 1px solid var(--bino-shell-line);
      border-radius: 16px;
      box-shadow: 0 14px 40px rgb(0 0 0 / 0.4);
    }
    #dock > * {
      flex: none;
    }
    #dock > #open-menu {
      flex: 0 1 auto;
      min-width: 0;
    }
    #dock .button {
      display: flex;
      gap: 8px;
      align-items: center;
      max-width: min(340px, 100%);
      min-height: 44px;
      padding: 0 13px;
      border: 1px solid transparent;
      border-radius: 11px;
      font-weight: 600;
      white-space: nowrap;
    }
    #dock .button:is(:hover, [aria-expanded="true"]) {
      background: var(--bino-shell-soft);
    }
    #dock .button.error {
      border-color: var(--bino-shell-error);
    }
    #dock .button .title {
      overflow: hidden;
      text-overflow: ellipsis;
    }
    #dock .button .spinner {
      width: 18px;
      height: 18px;
    }
    #dock .count {
      padding: 1px 7px;
      border-radius: 99px;
      background: var(--bino-shell-accent);
      color: var(--bino-shell-on-accent);
      font-size: 12px;
    }
    #dock .line {
      width: 1px;
      height: 26px;
      margin: 0 4px;
      background: var(--bino-shell-line);
    }
    :host([chromeless]) #dock .line {
      display: none;
    }
    .menu > :first-child {
      border-top: 0;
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
    :host([stage]) #outlet:not(.paged) {
      height: calc(100% - 16px); /* serve.css has this distance to the dock for .paged, a page casts a shadow there */
    }
    #outlet:focus-visible {
      outline-color: var(--bino-shell-on-canvas);
      outline-offset: -2px;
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
      background: var(--bino-shell-on-canvas);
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
    #content > #pager {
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
    #content:has(~ #foot) #pager {
      bottom: 14px; /* the footer keeps the distance to the edge of the screen */
    }
    #view {
      flex: 0 1000 auto; /* its texts go before a chip does */
      min-width: 84px;
      margin-left: auto;
    }
    :host([stage]) #view {
      flex: none;
      margin-left: 0;
    }
    bino-status {
      grid-area: content;
      place-self: start center;
      z-index: 12;
      margin-top: 16px;
      max-width: min(520px, 92%);
    }
    :host([stage]) bino-status[shown] {
      outline: 1px solid rgb(255 255 255 / 0.24); /* on a canvas that is as dark */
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
      #top,
      #foot,
      #dock,
      #frame,
      #progress,
      #pager,
      #scrim,
      bino-status {
        display: none !important;
      }
    }
  `];constructor(){super(),this._mq=window.matchMedia("(min-width: 1024px)"),this._syncMode(),this.chromeless=!1,this._path=I,this._query=window.location.search,this._epoch=0,this._loading=!1,this._busy=!1,this._covered=!1,this._emptyPage={},this._loadingText="",this._late=!1,this._timers=[],this._load=null,this._next=null,this._view=ui&&/^(fluent|paged)$/.exec(ci(pi))?.[0]||O.shell?.view,this._pages=null,this._nextPages=null}render(){var e=ce(this._path),t=ei(U,this._query,pe,w),i=t.some(function($){return $.changes}),n=new Set(t.map(function($){return $.param})).size,s=e?e.title:w.notFoundTitle,o=this.narrow&&this.sheetOpen,d=this._pages?.count||0,a=ui&&d>1?p`
      <bino-view-switch id="view" .view=${this._view} .small=${this.narrow||this.stage} .texts=${w}></bino-view-switch>`:"",v=this._pages?.paged&&d>1?p`
      <bino-pager id="pager" .at=${this._pages.at} .count=${d} .locked=${this._covered} .texts=${w}></bino-pager>`:"",_=O.shell?.header||Wi(O.shell?.title||""),f=O.shell?.footer,c=this._loading&&e!==ce(I),S=p`
      <bino-filters ?hidden=${this.folded||!U.length} .row=${this.topbar} .params=${U} .query=${this._query}
        .pageQuery=${new URL(this._shownURL||bi,window.location.origin).search} .invalid=${re} .fixed=${pe}
        .canReset=${i} .hasChips=${!this.topbar&&!this.stage} .epoch=${this._epoch} .texts=${w}></bino-filters>`,A=p`
      <p id="read-at" ?hidden=${this.folded||!ue}>${ue?p`${w.readAt} <time datetime=${ue}>${new Date(ue).toLocaleString(w.locale,{dateStyle:"medium",timeStyle:"short"})}</time>`:""}</p>`,P=re.length||U.some($=>$.optionsFailed||!pe[$.name]&&ye($,this._query)),T=this.stage?p`
      <h1 class="hidden-text" tabindex="-1">${s}</h1>
      <aside id="dock" aria-label=${w.sidebar} ?hidden=${this.chromeless&&d<2}>
        <bino-popup id="open-menu" dock .label=${w.menu} ?hidden=${this.chromeless}>
          <button slot="button" type="button" class="button" title=${s} aria-label="${w.menu}: ${s}" aria-busy=${c?"true":k}>
            ${c?p`<span class="spinner"></span>`:L.menu}<span class="title">${s}</span></button>
          <div class="menu">
            <bino-markup place="header" .markup=${_}></bino-markup>
            <bino-menu .entries=${Te} .current=${e} .loading=${c} .query=${this._query} .texts=${w}></bino-menu>
            ${A}
            <bino-markup id="footer" ?hidden=${!f} .markup=${f}></bino-markup>
          </div>
        </bino-popup>
        ${U.length?p`
          <bino-popup id="filter-menu" dock .label=${w.filters}>
            <button slot="button" type="button" class="button ${P?"error":""}" aria-label=${w.openFilters(n)}>
              ${L.filter}<span>${w.filters}</span>${n?p`<span class="count">${n}</span>`:""}</button>
            <div class="menu">${S}</div>
          </bino-popup>`:""}
        ${v?p`<span class="line"></span>${v}`:""}
        ${a?p`<span class="line"></span>${a}`:""}
      </aside>`:this.topbar?p`
      <header id="top">
        <h1 class="hidden-text" tabindex="-1">${s}</h1>
        <div id="routes">
          <bino-markup place="header" line .markup=${_}></bino-markup>
          <bino-menu tabs .entries=${Te} .current=${e} .loading=${c} .query=${this._query} .texts=${w}></bino-menu>
          ${a}
        </div>
        ${S}
      </header>`:p`
      <aside id="side" aria-label=${w.sidebar} role=${this.narrow?"dialog":k} aria-modal=${this.narrow?"true":k}
        ?inert=${this.narrow&&!this.sheetOpen}>
        <div id="head">
          <bino-markup place="header" ?hidden=${this.folded} .markup=${_}></bino-markup>
          <button id="fold" type="button" class="icon-button" ?hidden=${this.narrow}
            aria-controls="side" aria-expanded=${this.folded?"false":"true"} title=${this.folded?w.unfold:w.fold}
            aria-label=${this.folded?w.unfold:w.fold} @click=${()=>this._setFolded(!this.folded)}>${L.sidebar}</button>
          <button id="close" type="button" class="icon-button" ?hidden=${!this.narrow} aria-label=${w.close} @click=${this._closeSheet}>${L.close}</button>
        </div>
        <div id="middle">
          <bino-menu .entries=${Te} .current=${e} .loading=${c} .query=${this._query}
            .folded=${this.folded} .texts=${w}></bino-menu>
          ${S}
          <div id="open-filters" ?hidden=${!this.folded||!U.length}>
            <button type="button" class="icon-button" title=${w.openFilters(0)} aria-label=${w.openFilters(n)}
              @click=${this._openFilters}>${L.filter}${n?p`<span class="count">${n}</span>`:""}</button>
          </div>
          ${A}
        </div>
        <bino-markup id="footer" ?hidden=${this.folded||!f} .markup=${f}></bino-markup>
      </aside>
      <header id="bar" ?inert=${o}>
        <button id="open-sheet" type="button" class="icon-button" ?hidden=${!this.narrow} aria-haspopup="dialog" aria-controls="side"
          aria-expanded=${this.sheetOpen?"true":"false"} aria-label=${w.openSheet} @click=${this._openSheet}>${L.menu}</button>
        <h1 tabindex="-1">${s}</h1>
        ${this.narrow?a:""}
        <bino-chips ?hidden=${!t.length} .chips=${t} .texts=${w}></bino-chips>
        ${this.narrow?"":a}
      </header>`;return p`
      ${T}
      <main id="content" ?inert=${o}>
        <div id="outlet" aria-busy=${this._loading?"true":"false"} ?inert=${this._covered}><slot></slot></div>
        <div id="frame" class=${this._covered?"shown":""} aria-hidden="true"><div style=${Ie(this._emptyPage)}></div></div>
        ${this._busy?p`<div id="progress" aria-hidden="true"></div>`:""}
        ${this.stage?"":v}
      </main>
      ${this.topbar&&(f||ue)?p`
        <footer id="foot">
          <bino-markup id="footer" line ?hidden=${!f} .markup=${f}></bino-markup>
          ${A}
        </footer>`:""}
      <bino-status ?shown=${!!this._loadingText} .text=${this._loadingText} .late=${this._late} .texts=${w}></bino-status>
      <div id="scrim" @click=${this._closeSheet}></div>
    `}firstUpdated(){this._outlet=this.renderRoot.getElementById("outlet"),this._fit=Yt(this._outlet,()=>this.stage?zi:1),this._notPrinted=document.createElement("div"),this._notPrinted.className="bino-not-printed",this.prepend(this._notPrinted),this._pageIsShown(),this._mq.addEventListener("change",this._syncMode.bind(this)),document.addEventListener("keydown",this._onKeydown.bind(this)),this.addEventListener("bino-change",this._onChange.bind(this)),this.addEventListener("bino-reset",this._onReset.bind(this)),this.addEventListener("bino-cancel",this._cancelLoad.bind(this)),this.addEventListener("bino-turn",e=>this._turn(e.detail)),this.addEventListener("bino-view",e=>this._setView(e.detail)),this._outlet.addEventListener("touchstart",this._onTouchStart.bind(this),{passive:!0}),this._outlet.addEventListener("touchend",this._onTouchEnd.bind(this),{passive:!0}),this._initContent()}_pageIsShown(){this._shownURL=Y(),this._shownEntry=history.state,this._path=I,this._query=window.location.search,this._loading=!1,this.chromeless=!Te.length&&!U.length,this.requestUpdate()}_syncMode(){this.narrow=!this._mq.matches,this.sheetOpen=!1,this.topbar=!this.narrow&&O.shell?.layout==="topbar",this.stage=!this.narrow&&O.shell?.layout==="stage",this.folded=!this.narrow&&!this.topbar&&!this.stage&&!!ci(di),this._pages&&this._pages.paged!==this._isPaged(this._pages)&&this._layOut()}_isPaged(e){return this._view==="paged"&&e.count>(this.stage?0:1)}_setFolded(e){this.folded=e,fi(di,e?"1":"")}async _openFilters(){this._setFolded(!1),await this.updateComplete,this.renderRoot.getElementById("fold").focus()}async _openSheet(){this.sheetOpen=!0,await this.updateComplete,this.renderRoot.getElementById("close").focus()}async _closeSheet(){this.sheetOpen&&(this.sheetOpen=!1,await this.updateComplete,this.renderRoot.getElementById("open-sheet").focus())}_onKeydown(e){e.key==="Escape"&&this._closeSheet();var t=ji[e.key];!t||!this._pages?.paged||this.sheetOpen||e.defaultPrevented||e.ctrlKey||e.metaKey||e.altKey||e.shiftKey||gi(e)||(e.preventDefault(),this._turn(t,e.repeat))}_onTouchStart(e){var t=e.touches.length===1&&!(window.visualViewport?.scale>1.05)&&!gi(e);this._touch=t?{x:e.touches[0].clientX,y:e.touches[0].clientY}:null}_onTouchEnd(e){if(this._touch){var t=e.changedTouches[0].clientX-this._touch.x,i=e.changedTouches[0].clientY-this._touch.y;this._touch=null,Math.abs(t)>=50&&Math.abs(t)>2*Math.abs(i)&&this._turn(t<0?1:-1)}}_turn(e,t){var i=this._pages;if(!(!i?.paged||this._covered)){var n=Math.max(0,Math.min(i.count-1,i.at+e));if(n!==i.at&&(i.show(n),this.requestUpdate(),!this._load?.isBack)){var s=Y()+xe(n);t?history.replaceState(history.state,"",s):(history.pushState(history.state+1,"",s),this._shownEntry=history.state)}}}_setView(e){this._view=e,fi(pi,e),this._layOut()}_layOut(){this._nextPages?.setPaged(this._isPaged(this._nextPages));var e=this._pages;this._isPaged(e)&&(e.at=e.mostIn(this._outlet.getBoundingClientRect())),e.setPaged(this._isPaged(e)),this._showPages(e),e.paged||this._scrollToPage(e.at),this._syncAddress(),e.drawRest()}_showPages(e){this._pages=e,this._outlet.classList.toggle("paged",!!e?.paged),this._fit.rebind(),this._updateNotPrinted(),this.requestUpdate()}_updateNotPrinted(){var e=this._pages?.waiting;this._notPrinted.textContent=e?w.notPrinted(e,this._pages.count):""}_syncAddress(){var e=this._pages;if(!(!e||this._view!=="paged"||this._load?.isBack)){var t=window.location.hash;(/^#page=/.test(t)?t!==xe(e.at):e.pageOf(t)!==e.at)&&history.replaceState(history.state,"",Y()+xe(e.at))}}_scrollToPage(e){var t=this._pages.element(e);if(t){var i=parseFloat(getComputedStyle(this._pages.report).paddingTop);this._outlet.scrollTop+=t.getBoundingClientRect().top-this._outlet.getBoundingClientRect().top-i}}_initContent(){if(this._started=jt(),O.error){this._showPageError(O.error);return}if(We&&We.length>0){document.readyState==="loading"?document.addEventListener("DOMContentLoaded",this._showMissingParamsMessage.bind(this)):this._showMissingParamsMessage();return}this._started=this._started.then(this._injectInitialContent.bind(this))}_injectInitialContent(){if(Ke){var e=mi(Ke);Ke=null;var t=window.location.hash,i=this._takePages(e);i.at=i.pageOf(t),i.setPaged(this._isPaged(i)),this._shownReport().replaceWith(e),this._showPages(i),this._load||this._syncAddress(),i.paged?i.drawRest():t&&oe(e).then(()=>{i===this._pages&&!i.paged&&!this._outlet.scrollTop&&this._scrollToPage(i.at)})}}_takePages(e){return new ze(e,()=>{this._updateNotPrinted(),this.stage&&this._fit.rebind()})}_addBanner(e){var t=document.createElement("div");return t.className="bino-missing-params-banner",t.setAttribute("role","alert"),He(p`
      <div class="bino-missing-icon">⚠</div>
      <div class="bino-missing-text">${e}</div>`,t),this.prepend(t),this._outlet.scrollTop=0,t}_removeBanners(){this.querySelectorAll(".bino-missing-params-banner").forEach(function(e){e.remove()})}_clearPage(){this.querySelectorAll("bn-context").forEach(function(e){e.remove()}),this._removeBanners(),this._pages?.stop(),this._showPages(null)}_showMissingParamsMessage(){this._clearPage(),this._addBanner(p`
      <strong>${re.length?w.refusedTitle(re.length):w.missingTitle}</strong>
      ${re.map(function(e){var t=U.find(function(i){return i.name===e.name});return p`<p>${w.refused(Ae(t),e.value)} ${e.reason}</p>`})}
      ${We.length>re.length?p`<p>${w.fillIn[0]} <span class="required">*</span> ${w.fillIn[1]}</p>`:""}`)}_showPageError(e){this._clearPage(),this._addBanner(p`
      ${e.status===404?p`<strong>${w.notFoundTitle}</strong><p>${w.notFound} ${w.chooseInMenu}</p>`:p`<strong>${w.failedTitle}</strong><p>${w.failed} ${w.tryLater}</p>`}
      <p>${w.errorID(e.id)}</p>`)}_onChange(e){this._apply(e.detail.changes,e.detail.wait)}_onReset(){this._epoch++,this._apply(ti(U,pe),0)}async _apply(e,t){var i=we(U.flatMap(H),this._query,e),n=wt(I,i),s=document.activeElement!==document.body;if(this._path!==I){this._query=i;var o=new URL(this._load.url,window.location.origin),d=ce(this._path)?.params||[];i=we(d,o.search,e),i!==j(o.search,d)&&this._loadContent(wt(o.pathname,i),!0,t)}else U.some(function(a){return!pe[a.name]&&ye(a,i)})?(this._stopLoad(),this._endFeedback(),this._loading=!1,this._path=I,this._query=i):n===this._shownURL&&!O.error?(this._load&&this._cancelLoad(),this._query=i):n!==this._load?.url&&this._loadContent(n,!0,t);await this.updateComplete,await Promise.all(Array.from(this.renderRoot.querySelectorAll("bino-chips, bino-filters"),function(a){return a.updateComplete})),s&&document.activeElement===document.body&&this._focusStart()}_follow(e,t,i){if(this._closeSheet(),this.renderRoot.getElementById("open-menu")?.close(),e!==ce(I)){var n=new URLSearchParams(t),s=U.map(H).filter(function(a){return n.has(a[0])||n.has(a[1])}).flat(),o=(e.params||[]).filter(function(a){return!n.has(a)&&!s.includes(a)});t=[j(this._query,o),n.toString()].filter(Boolean).join("&")}var d=wt(e.path,t.replace(/^\?/,""));i&&d===this._shownURL&&!this._load&&!O.error?window.location.hash=i:this._navigateTo(d,i)}_navigateTo(e,t){this._loadContent(e,!0,void 0,t)}async _loadContent(e,t,i,n=""){this._load||(this._focused=De()),this._stopLoad();var s=new AbortController;this._load={stop:s,url:e,isBack:!t};var o=Re(e)===Re(I);this._showTarget(e,o),this._startFeedback(e,o);var d=this,a=function(){return n||(o&&d._pages?.paged?xe(d._pages.at):"")},v=function(f){return f.pageOf(t?a():window.location.hash)};try{if(i&&await Ge(i),s.signal.aborted)return;if(O.error){this._loadWhole(e,t,n);return}var _=await this._fetchPage(e,s.signal,!0);if(s.signal.aborted)return;if(_.config.version!==O.version){this._loadWhole(e,t,a());return}if(_.report&&(await Ki(_.report,s.signal),await this._drawHidden(_.report,v,s.signal),s.signal.aborted))return}catch(f){if(s.signal.aborted)return;console.error("bino: navigation failed",f),this._cancelLoad(),this._showLoadError(f);return}We=_.config.missingParams||[],re=_.config.invalidParams||[],pe=_.config.fixedParams||{},U=_.config.queryParams||[],I=_.config.currentPath||I,ue=_.config.readAt,document.documentElement.lang=_.language,w=at(_.language),_.report?(this._shownReport()||this._closeSheet(),n=t?a():window.location.hash,this._swap(o&&t),!this._pages.paged&&n&&this._scrollToPage(this._pages.at)):(n="",this._showMissingParamsMessage()),t&&e!==Y()&&history.pushState(history.state+1,"",e+n),document.title=_.title,this._load=null,this._syncAddress(),this._endFeedback(),this._pageIsShown(),(i===void 0||!o)&&this._epoch++,this._restoreFocus()}_loadWhole(e,t,i){var n=this;this._load.stop.signal.addEventListener("abort",function(){window.stop()}),window.addEventListener("pagehide",function(){n._load=null,n._giveUp()},{once:!0}),t&&e!==Y()?window.location.assign(e+i):window.location.reload()}async _fetchPage(e,t,i){var{response:n,text:s}=await vi(e,t),o=n.headers.get("Retry-After");if(i&&n.status===503&&o&&o<=30)return await Ge(o*1e3),this._fetchPage(e,t,!1);if(n.status===429)throw Pe(w.tooMany,o>0?w.tryIn(o):w.tryLater);var d=new DOMParser().parseFromString(s,"text/html"),a=d.getElementById("bino-serve-config")?.textContent||"",v=a.match(/window\.__binoServeConfig\s*=\s*(\{[\s\S]*\})\s*;?\s*$/);if(!v)throw Pe(n.ok?w.noReportPage:w.status(n.status));var _=JSON.parse(v[1]);if(_.error)throw _.error.status===404?Pe(w.notFound,w.chooseInMenu,_.error.id):Pe(w.failed,w.tryLater,_.error.id);return{config:_,title:d.title,language:d.documentElement.lang,report:mi(_.initialContextBase64)}}_shownReport(){return this.querySelector("bn-context:not(.bino-next, .bino-old)")}async _drawHidden(e,t,i){if(await Promise.race([this._started,Ge(2e3)]),!i.aborted){Ke="";var n=this._shownReport();this._oldSeparator=n&&n.getAttribute("group-separator"),this._mustCover=!!n&&this._oldSeparator!==e.getAttribute("group-separator"),this._mustCover&&(this._covered=this._measurePage(),this.stage&&(this._pages.drawAgain(),this._fit.rebind()),n.removeAttribute("group-separator")),this._pages?.stop();var s=this._nextPages=this._takePages(e);s.at=t(s),s.setPaged(this._isPaged(s)),e.classList.add("bino-next"),e.inert=!0,this._next=e,this._paper=document.createElement("style"),this._paper.textContent=Array.from(document.querySelectorAll("style[data-bn-page-size]"),function(d){return d.textContent}).pop()||"",e.append(this._paper),this._notPrinted.after(e),this._fit.rebind();var o=()=>Promise.all([oe(e,i),this.stage&&s.paged&&Promise.race([s.drawCurrent(i),Ge(2e3)])]);for(await o();s.paged&&s.at!==t(s)&&!i.aborted;)s.show(t(s)),await o()}}_swap(e){var t=this._next,i=this._shownReport(),n=this._outlet,s=e?n.scrollTop:0,o=i&&i.getBoundingClientRect().top,d=this._pages?.paged&&i?.offsetHeight;if(this._next=null,this._paper.remove(),this._removeBanners(),t.classList.remove("bino-next"),t.inert=!1,i&&this._covered)i.remove();else if(i){i.classList.add("bino-old"),i.inert=!0;var a=this._fit;setTimeout(function(){i.remove(),a.rebind()},200)}if(this._showPages(this._nextPages),this._nextPages=null,this._pages.drawRest(),n.scrollTop=s,i){var v=o-n.getBoundingClientRect().top+n.scrollTop;i.style.top=v+"px",i.style.height=(d||Math.max(0,Math.max(t.offsetHeight,n.clientHeight)-v))+"px"}}_showTarget(e,t){this._path=t?I:Re(e),t&&(this._query=new URL(e,window.location.origin).search),this._loading=!0}_startFeedback(e,t){var i=this,n=ce(e)?.title;this._timers.forEach(clearTimeout),this._loadingText="",this._late=!1,this._mustCover=!1,this._timers=[setTimeout(function(){i._busy=!0,i._covered=(!t||i._mustCover)&&i._measurePage();var s=i._shownReport();s&&s.classList.toggle("bino-pale",!i._covered)},100),setTimeout(function(){i._loadingText=w.loading(n)},600),setTimeout(function(){i._late=!0},3e3)]}_endFeedback(){this._timers.forEach(clearTimeout),this._busy=!1,this._covered=!1,this._loadingText="",this._late=!1;var e=this._shownReport();e&&e.classList.remove("bino-pale")}_measurePage(){var e=this._pages?.paged?".bino-current":"bn-layout-page",t=Array.from(this.querySelectorAll("bn-context:not(.bino-next, .bino-old) > "+e),function(s){return s.getBoundingClientRect()}),i=this._outlet.getBoundingClientRect(),n=t.find(function(s){return s.bottom>i.top});return n?(this._emptyPage={top:t[0].top-i.top+this._outlet.scrollTop+"px",left:n.left-i.left+"px",width:n.width+"px",height:n.height+"px"},!0):!1}_stopLoad(){if(this._load&&(this._load.stop.abort(),this._load=null,this._next)){this._next.remove(),this._next=null,this._nextPages.stop(),this._nextPages=null,this._pages?.drawRest();var e=this._shownReport();if(e){this._oldSeparator&&e.setAttribute("group-separator",this._oldSeparator);var t=document.createComment("");e.append(t),t.remove()}this._fit.rebind()}}async _giveUp(){if(this._stopLoad(),this._endFeedback(),this._path=I,this._query=new URL(this._shownURL,window.location.origin).search,this._loading=!1,this._mustCover){if(this._covered=this._measurePage(),await oe(this._shownReport()),this._load)return;this._covered=!1}this._restoreFocus()}async _restoreFocus(){await this.updateComplete,!(!ae()||document.activeElement!==document.body)&&(this._focused.focus({preventScroll:!0}),this._focused!==document.body&&document.activeElement===document.body&&this._focusStart())}_focusStart(){if(!(this.topbar&&this.renderRoot.querySelector("bino-menu").focusCurrent())){if(this.stage){this.renderRoot.querySelector("#dock [open] > .button, #dock .button").focus({preventScroll:!0});return}this.renderRoot.querySelector(this.sheetOpen?"#close":"h1").focus({preventScroll:!0})}}_cancelLoad(){if(this._giveUp(),this._shownURL!==Y()){var e=this._shownEntry-history.state;e?history.go(e):history.replaceState(history.state,"",this._shownURL)}}_onPopState(){if(this._shownURL!==Y()){this._loadContent(Y(),!1);return}history.state===null&&history.replaceState(this._shownEntry+1,"");var e=history.state!==this._shownEntry;this._shownEntry=history.state,this._load?.isBack&&this._giveUp(),e&&this._showPlace(window.location.hash),this._syncAddress()}_showPlace(e){var t=this._pages;t&&(t.paged?(t.show(t.pageOf(e)),this.requestUpdate()):/^#page=/.test(e)&&this._scrollToPage(t.pageOf(e)))}_showLoadError(e){this._loadError&&this._loadError.remove(),this._loadError=this._addBanner(p`
      <strong>${w.loadFailedTitle}</strong>
      <p>${e.message} ${e.help||w.tryAgain}</p>
      ${e.id?p`<p>${w.errorID(e.id)}</p>`:""}
      <p>${w.notChanged}</p>`)}};customElements.define("bino-serve-shell",yt);document.addEventListener("click",function(r){if(!(r.defaultPrevented||r.button||r.metaKey||r.ctrlKey||r.shiftKey||r.altKey)){var e=r.composedPath().find(function(o){return o.matches?.("a[href]")});if(!(!e||(e.getAttribute("target")||"_self")!=="_self")){var t=e.getAttribute("href");if(!(!t||t.startsWith("http")||t.startsWith("//")||t.startsWith("#"))){var i=new URL(t,window.location.origin),n=ce(i.pathname),s=document.querySelector("bino-serve-shell");n&&s&&(r.preventDefault(),s._follow(n,i.search,i.hash))}}}});window.addEventListener("popstate",function(){var r=document.querySelector("bino-serve-shell");r&&r._onPopState()});O.error||history.replaceState(history.state||0,"",bi+window.location.hash);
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
