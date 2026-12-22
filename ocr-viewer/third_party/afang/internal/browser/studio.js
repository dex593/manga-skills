(function studio(operation, key, text, path, instruction, knownInstructions) {
  const suffixOf = value => knownInstructions.find(s => value.endsWith(s) && /\s$/.test(value.slice(0,-s.length)));
  const visible = (el) => el?.getClientRects().length && !el.closest("[hidden],[aria-hidden=true],[inert]");
  const query = (selector) => [...document.querySelectorAll(selector)].filter(visible);
  const aiStudio = /^(?:\/u\/\d+)?\/prompts\//.test(location.pathname);
  const chatGPT = /^\/(?:c\/[\w-]+\/?)?$/.test(location.pathname);
  const userTurn = aiStudio ? "ms-chat-turn .chat-turn-container.user,ms-chat-turn[data-turn-role=user i]" : "user-query,[data-message-author-role=user],[data-chatgpt-search-unit-key$=':user']";
  const modelTurn = aiStudio ? "ms-chat-turn .chat-turn-container.model,ms-chat-turn[data-turn-role=model i]" : 'model-response,[data-message-author-role="assistant"],[data-response-body]';
  const allTurns = userTurn + "," + modelTurn;
  function accountEmail() {
    if (aiStudio) {
      const button = document.querySelector("ms-account-switcher button.account-switcher-button");
      const address = [button?.title,button?.ariaLabel,button?.innerText].join(" ").match(/[\w.!#$%&'*+/=?^`{|}~-]+@[\w-]+(?:\.[\w-]+)+/i);
      if (address) return address[0];
    }
    const accountLink = 'a[href^="https://accounts.google.com/SignOutOptions"]';
    const accounts = [...document.querySelectorAll(accountLink + ',a[aria-label],button[aria-label],[role=button][aria-label]')];
    const hiddenEmails = new Set();
    for (const el of accounts) {
      if (el.closest("user-query,model-response,[data-message-author-role],nav,[role=menu]")) continue;
      const name = el.getAttribute("aria-label") || el.title || "";
      if (!el.matches(accountLink) &&
          !/^(?:google account|tài khoản google)\s*:/i.test(name)) continue;
      const email = name.match(/[\w.!#$%&'*+/=?^_{|}~-]+@[\w-]+(?:\.[\w-]+)+/i);
      if (email && visible(el)) return email[0];
      if (email && el.matches(accountLink)) hiddenEmails.add(email[0]);
    }
    return hiddenEmails.size === 1 ? [...hiddenEmails][0] : "";
  }
  if (operation === "account") {
    if (location.pathname !== "/settings/account") return null;
    const row = document.querySelector('main #account-email,main [data-settings-search-entry="account-email"]');
    return row?.innerText.match(/[\w.!#$%&'*+/=?^`{|}~-]+@[\w-]+(?:\.[\w-]+)+/i)?.[0] || null;
  }
  if (operation === "usage") {
    if (!/^\/(?:u\/\d+\/)?usage\/?$/.test(location.pathname) || !key || accountEmail() !== key) return null;
    const root = document.querySelector("usage-limits,usage-page,main,[role=main]");
    if (!root) return null;
    const sections = {
      session: /^(?:current (?:usage|session)|session(?: (?:limit|usage))?|5[- ]hour (?:limit|usage)|(?:mức sử dụng|phiên) hiện tại|hạn mức (?:theo phiên|5 giờ))$/i,
      week: /^(?:weekly(?: (?:limits?|usage))?|(?:mức sử dụng|hạn mức|giới hạn) (?:hằng|hàng) tuần)$/i
    };
    const result = {};
    let section;
    for (const line of root.innerText.split(/\n+/).map(l => l.trim())) {
      const period = Object.keys(sections).find(k => sections[k].test(line));
      if (period) { section = period; continue; }
      if (!section || !line) continue;
      const pct = line.match(/^(?:(?:đã (?:dùng|sử dụng)|còn lại)\s*:?\s*)?(\d+(?:[.,]\d+)?)\s*%(?:\s*(?:used|remaining|left|đã (?:dùng|sử dụng)|còn lại))?$/i);
      if (pct) {
        const n = Number(pct[1].replace(",", "."));
        if (n <= 100) result[section] = /remaining|left|còn lại/i.test(line) ? n : Math.round((100 - n) * 100) / 100;
        section = null;
      } else if (!/^(?:info(?:_outline)?$|reset|đặt lại|làm mới|refresh)/i.test(line)) section = null;
    }
    return Object.keys(result).length ? result : null;
  }
  // Gemini mounts a second editable with zero width next to the prompt textbox.
  const findEditors = selector => query(selector).filter(el => el.clientWidth > 0 && el.clientHeight > 0 &&
    getComputedStyle(el).visibility === "visible" && !el.disabled && !el.readOnly &&
    // ChatGPT renders the textbox before ProseMirror attaches its paste handlers.
    !(chatGPT && el.classList.contains("ProseMirror") && !el.pmViewDesc) &&
    !el.closest("[inert],ms-chat-turn,user-query,model-response,[data-message-author-role],[data-chatgpt-search-unit-key],[data-response-body],[role=dialog],[role=search],nav,aside"));
  let editors = findEditors(aiStudio ? "ms-prompt-input-wrapper textarea,ms-prompt-box textarea,textarea[formcontrolname=promptText]" : "rich-textarea [contenteditable=true][role=textbox]");
  if (!editors.length) editors = findEditors("rich-textarea [contenteditable=true]");
  if (!editors.length) editors = findEditors("[contenteditable=true][role=textbox],textarea");
  const editor = editors.length === 1 ? editors[0] : null;
  function normalize(value) {
    return value.replace(/\r\n?/g, "\n").replace(/\u00a0/g, " ").normalize("NFC").trim();
  }
  // Read logical lines. innerText collapses repeated spaces and adds paragraph margins.
  function richText(node) {
    let value = "", previousBlock = false;
    for (const child of node.childNodes) {
      const block = child.nodeName === "P" || child.nodeName === "DIV";
      if (child.previousSibling && (block || previousBlock)) value += "\n";
      if (child.nodeType === Node.TEXT_NODE) value += child.data;
      else if (child.nodeName === "BR") value += child.nextSibling ? "\n" : "";
      else value += richText(child);
      previousBlock = block;
    }
    return value;
  }
  function draftText() {
    if (!editor) return "";
    const value = editor.value ?? richText(editor);
    return /^[\s\u200b]*$/.test(value) ? "" : normalize(value);
  }
  function discardText() {
    editor.focus({preventScroll:true});
    if (editor.isContentEditable) getSelection().selectAllChildren(editor);
    else editor.select();
    document.execCommand("delete");
    return !draftText();
  }
  if (operation === "discardDraft") {
    if (location.pathname !== path) throw Error("Cuộc trò chuyện đã thay đổi.");
    if (draftText()) discardText();
    return true;
  }
  const transcript = () => query(allTurns).length;
  const fresh = document.gwbFreshChat;
  if (fresh) {
    if (fresh.path !== location.pathname || transcript()) fresh.end();
    else if (editor) {
      if (draftText()) discardText();
      const empty = fresh.clearAttachments();
      if (operation === "focus" || operation === "focusEditor") {
        if (!empty) throw Error("Gemini đang gỡ ảnh cũ khỏi ô soạn.");
        fresh.end();
      }
    }
  }
  if (operation === "focusEditor") {
    editor?.focus();
    return !!editor && document.activeElement === editor;
  }
  const buttons = query("button");
  const label = (button) => button.getAttribute("aria-label") || button.title || "";
  const stop = (aiStudio && !!query("button.run-button .stoppable-spinner,ms-run-button button[aria-label^=Stop i]").length) || buttons.some(
    (el) => !el.disabled && el.ariaDisabled !== "true" && getComputedStyle(el).visibility === "visible" &&
      (/^(stop response|stop generating|stop responding|dừng (tạo|phản hồi|trả lời)|ngừng (tạo|phản hồi))/i.test(
        label(el)
      ) || (chatGPT && /^(?:stop|ngừng|dừng)$/i.test(label(el)) && !el.closest(allTurns + ",nav,aside")) || el.matches('[data-test-id="stop-button"],[data-testid="stop-button"],[data-composer-stop],.stop-button'))
  );
  if (operation === "newChat") {
    if (!chatGPT || location.pathname !== path) return false;
    const button = query('nav button,nav a,[data-testid="create-new-chat-button"]').find(el =>
      !el.disabled && /^(?:new chat|trò chuyện mới|cuộc trò chuyện mới|chat mới)$/i.test((label(el) || el.innerText).trim()));
    if (!button) return false;
    button.click();
    return true;
  }
  if (operation === "newChatReady") {
    if (location.pathname !== path || !editor || stop || transcript()) return false;
    function clearAttachments() {
      for (const tile of tiles()) {
        const buttons = tile.matches("button") ? [tile] : [...tile.querySelectorAll("button")];
        const remove = buttons.find(b => !b.disabled && !b.gwbDiscarded && /remove|close|xóa|xoá|đóng|loại bỏ/i.test(label(b)));
        if (remove) { remove.gwbDiscarded = true; remove.click(); }
      }
      return !tiles().length;
    }
    if (!clearAttachments() || (draftText() && !discardText())) return false;
    // Gemini can hydrate its saved draft after an empty composer is already usable.
    const controller = new AbortController();
    const end = () => {controller.abort(); delete document.gwbFreshChat;};
    for (const event of ["beforeinput","paste","drop","change","pointerdown"]) {
      document.addEventListener(event, end, {capture:true,signal:controller.signal});
    }
    document.gwbFreshChat = {path,clearAttachments,end};
    return true;
  }
  if (operation === "restore") {
    if (location.pathname !== path || !editor || stop || (accountEmail() || document.gwbChatDocument) !== text ||
        draftText() || query(allTurns).length ||
        query("dialog[open],[role=dialog]").length) return false;
    location.replace(key);
    return true;
  }
  const generated = aiStudio ? "ms-chat-turn .chat-turn-container.model img,ms-chat-turn[data-turn-role=model i] img" :
    'generated-image img, single-image img, [data-test-id*="generated-image"] img, model-response img, [data-message-author-role="assistant"] img, [data-testid="generated-image-preview"] img';
  const images = query(generated).filter(
    (img) =>
      img.complete &&
      img.naturalWidth >= 80 &&
      img.naturalHeight >= 80 &&
      !(chatGPT && img.closest('[aria-busy=true]')) &&
      !img.closest(".avatar,mat-icon")
  );
  function imageKey(img) {
    if (img.gwbImageSource !== img.currentSrc || !img.gwbImageID) {
      img.gwbImageSource = img.currentSrc;
      img.gwbImageID = crypto.randomUUID();
    }
    return img.gwbImageID;
  }
  const picker = (aiStudio && query("ms-model-selector button,button.model-selector,button[aria-haspopup=dialog][aria-label*=model i]")[0]) || buttons.find((b) => /mode.{0,10}picker|model.{0,10}picker|select (a )?(model|mode)|chọn (chế độ|mô hình)/i.test(label(b)) ||
    b.matches('[data-test-id="bard-mode-menu-button"],[data-test-id="model-selector-button"],[data-test-id="model-switcher"],[data-testid="model-switcher-dropdown-button"],[data-composer-model-picker] button'));
  const currentModel = picker && (label(picker).match(/(?:hiện tại là|currently(?: selected)?(?: is)?|current(?: mode| model)? is)[:, ]+(.+)/i)?.[1] ||
    (aiStudio ? picker.innerText.split(/\n/)[0] : picker.innerText).replace(/expand_more|arrow_drop_down/gi, "").trim());
  if (["models", "model", "closeModels"].includes(operation)) {
    const modelPanel = aiStudio && document.querySelector("mat-dialog-container ms-model-carousel-row")?.closest("mat-dialog-container");
    if (modelPanel && location.pathname === path) {
      if (operation === "closeModels") {
        modelPanel.querySelector("button[aria-label^=Close i]")?.click();
        return true;
      }
      const all = [...modelPanel.querySelectorAll(".model-categories-container button")].find(b => /^(all|tất cả)$/i.test(b.innerText.trim()));
      if (operation === "models" && all && !all.classList.contains("ms-button-active") && !modelPanel.gwbListedAll) {
        modelPanel.gwbListedAll = true;
        all.click();
        return [];
      }
      const items = [...modelPanel.querySelectorAll("ms-model-carousel-row button.content-button")].filter(visible);
      if (operation === "model") {
        const item = items.find(b => b.gwbModelKey === key);
        if (!item || item.disabled) throw Error("Model này hiện không khả dụng.");
        item.click();
        return true;
      }
      return items.map(b => {
        const name = b.querySelector(".model-title-text")?.innerText.trim();
        const id = b.querySelector(".model-subtitle")?.innerText.trim();
        b.gwbModelKey ||= crypto.randomUUID();
        const badges = [...b.querySelectorAll("ms-badge")].map(el => el.innerText.trim());
        return {key:b.gwbModelKey, name:name || id, description:[id,...badges].filter(Boolean).join(" · "), selected:name === (currentModel || document.gwbSelectedModel), disabled:b.disabled};
      }).filter(item => item.name);
    }
    if (location.pathname !== path || !picker) throw Error("Gemini chưa có menu model ở cuộc trò chuyện này.");
    if (aiStudio && operation === "models") {
      document.gwbSelectedModel = currentModel;
      if (!document.querySelector("mat-dialog-container")) picker.click();
      return [];
    }
    const menus = '[role=menu],[role=listbox],.mat-mdc-menu-panel';
    const itemSelector = '[role=menuitemradio],[role=menuitemcheckbox],[role=menuitem],[role=option],[data-test-id*="mode-option"],[data-test-id*="model-option"],button';
    const controlled = el => document.getElementById(el?.getAttribute("aria-controls") || "");
    const rows = menu => visible(menu) ? [...menu.querySelectorAll(itemSelector)].filter(el =>
      visible(el) && el.closest(menus) === menu && !menu.contains(el.parentElement.closest(itemSelector))) : [];
    const linesOf = el => (el.innerText || label(el)).split(/\n+/).map(s => s.trim()).filter(s =>
      s && !/^(?:check(?:_circle)?|done|lock(?:_outline)?|chevron_right|arrow_right|keyboard_arrow_right|✓|›)$/i.test(s));
    const thinking = el => /thinking[-_]level/i.test(el.dataset.testId || "") ||
      [label(el), ...linesOf(el)].some(s => /^(?:cấp độ tư duy|thinking levels?|level of thinking)(?:\s*[:·(]|$)/i.test(s.trim()));
    const hasIcon = (el, pattern) => [...el.querySelectorAll("mat-icon,svg,[data-icon],[fonticon],.material-symbols-outlined")].some(icon =>
      visible(icon) && ["data-mat-icon-name", "data-icon", "fonticon", "aria-label"].map(a => icon.getAttribute(a) || "").concat(icon.textContent.trim()).some(name => pattern.test(name)));
    const disabled = el => !!el.disabled || el.ariaDisabled === "true" || hasIcon(el, /^(?:lock|lock_outline|locked)$/i);
    const openedMenus = () => query(menus).filter(menu => !picker.gwbOtherMenus?.includes(menu));
    const root = () => [controlled(picker), picker.gwbRootMenu, ...openedMenus()].find(el => rows(el).length);
    if (operation === "closeModels") {
      if (picker.gwbMenuOpen && (visible(picker.gwbRootMenu) || visible(controlled(picker)) || picker.ariaExpanded === "true")) picker.click();
      picker.gwbMenuOpen = false;
      picker.gwbRootMenu = picker.gwbLevelTrigger = null;
      picker.gwbOtherMenus = null;
      return true;
    }
    if (!picker.gwbMenuOpen && operation === "models" && !key) {
      if (!visible(controlled(picker)) && picker.ariaExpanded !== "true") {
        picker.gwbOtherMenus = query(menus);
        picker.click();
      }
      picker.gwbMenuOpen = true;
    }
    const menu = root();
    if (menu) picker.gwbRootMenu = menu;
    let options = rows(menu);
    const power = chatGPT && menu?.querySelector("[data-reasoning-slider]");
    if (power) {
      picker.gwbPowerKey ||= crypto.randomUUID();
      const target = picker.gwbPowerOptions?.find(item => item.key === key);
      if (key === picker.gwbPowerKey || (operation === "model" && target)) {
        if (!visible(power)) {
          options.find(el => el.ariaChecked === "true")?.click();
          return operation === "model" ? false : [];
        }
        const slider = power.querySelector("[role=slider]");
        const min = Number(slider?.ariaValueMin), max = Number(slider?.ariaValueMax), value = Number(slider?.ariaValueNow);
        if (!slider || max < min || max - min > 10 || !Number.isFinite(value)) throw Error("Không đọc được cấp độ tư duy của ChatGPT.");
        if (operation === "model") {
          if (target.level === value) return true;
          power.focus();
          power.dispatchEvent(new KeyboardEvent("keydown", {key:target.level < value ? "ArrowLeft" : "ArrowRight", bubbles:true}));
          return false;
        }
        picker.gwbPowerOptions = Array.from({length:max-min+1}, (_, i) => ({key:crypto.randomUUID(),level:min+i}));
        return picker.gwbPowerOptions.map(item => ({key:item.key, name:label(power) + " " + (item.level-min+1) + " / " + (max-min+1),
          description:item.level === value ? currentModel : "", selected:item.level === value, disabled:power.ariaDisabled === "true"}));
      }
      if (operation === "models" && !key && visible(power)) {
        menu.querySelector("[data-model-picker-view-toggle]")?.click();
        return [];
      }
    }
    if (operation === "models" && key) {
      const trigger = options.find(el => el.gwbModelKey === key && thinking(el)) || picker.gwbLevelTrigger;
      if (!trigger || trigger.gwbModelKey !== key || disabled(trigger)) throw Error("Cấp độ tư duy hiện không khả dụng.");
      if (picker.gwbLevelTrigger !== trigger) {
        picker.gwbLevelTrigger = trigger;
        trigger.click();
        if (!visible(controlled(trigger))) trigger.dispatchEvent(new MouseEvent("mouseenter", {view:window}));
      }
    }
    const trigger = picker.gwbLevelTrigger;
    if (trigger) {
      const sub = [controlled(trigger), ...openedMenus()].find(el => el && el !== menu && rows(el).length);
      options = rows(sub);
    }
    if (operation === "model") {
      const option = options.find(el => el.gwbModelKey === key);
      if (!option || thinking(option) || disabled(option)) throw Error("Lựa chọn này hiện không khả dụng.");
      option.click();
      return true;
    }
    const titleAtEnd = !trigger && options.some(el => linesOf(el).length > 1 && linesOf(el).at(-1) === currentModel);
    const result = options.map(el => {
      el.gwbModelKey ||= crypto.randomUUID();
      const lines = linesOf(el), submenu = !trigger && thinking(el);
      const selected = el.ariaChecked === "true" || el.ariaSelected === "true" ||
        (!trigger && lines.some(line => line === currentModel || line.replace(/^\d+(?:\.\d+)*\s+/, "") === currentModel)) ||
        hasIcon(el, /^(?:check|check_circle|checkmark|done)$/i);
      const name = titleAtEnd && !submenu ? lines.pop() : lines.shift();
      return { key:el.gwbModelKey, name:name || label(el), description:lines.join(" "), submenu, selected, disabled:disabled(el) };
    });
    if (power) result.push({key:picker.gwbPowerKey, name:label(power), submenu:true});
    return result;
  }
  const responseSelector = modelTurn;
  const retryName = /^(?:(?:regenerate|redo|retry|try again)(?: (?:this |the )?(?:image|response|draft|answer))?|(?:tạo lại|thử lại|làm lại)(?: (?:hình ảnh|ảnh|câu trả lời|phản hồi))?)[.!]?$/i;
  function retryControl(img) {
    const response = img.closest(responseSelector);
    const actions = 'message-actions,response-actions,[data-test-id="response-actions"],.response-actions';
    const sibling = response?.nextElementSibling;
    const roots = [response, sibling?.matches(actions) && sibling, img.closest("response-container,.response-container,[data-response-id]"), img.closest(".conversation-container,[data-turn-id]")];
    for (const root of roots) {
      if (!root || root.querySelectorAll(responseSelector).length > 1) continue;
      const choices = [...root.querySelectorAll('button,[role=button]')].filter(el =>
        !el.closest('[role=menu],user-query,[data-message-author-role=user]') &&
        ([label(el), el.getAttribute("mattooltip") || ""].some(name => retryName.test(name.trim())) || (aiStudio && el.matches("button.rerun-button,button[name=rerun-button],button[aria-label^=Rerun i]")) ||
         /^(?:regenerate|redo|retry)(?:-response|-image)?-button$/i.test(el.dataset.testId || "") ||
         (el.closest(actions) && el.querySelector('[data-mat-icon-name="refresh"],[data-mat-icon-name="replay"],[fonticon="refresh"]'))));
      if (choices.length === 1 && !choices[0].disabled && choices[0].ariaDisabled !== "true") return choices[0];
    }
  }
  if (operation === "regenerate" || operation === "retryMenu") {
    if (location.pathname !== path) throw Error("Cuộc trò chuyện đã thay đổi.");
    const img = images.find(el => imageKey(el) === key);
    if (operation === "regenerate") {
      const button = img && retryControl(img);
      if (stop || !button) throw Error("Gemini hiện không cho tạo lại phản hồi này.");
      const before = query('[role=menu],.mat-mdc-menu-panel');
      img.gwbRetry = {button, before};
      button.click();
      return button.matches('[aria-haspopup=menu],[aria-haspopup=true],[aria-controls],.mat-mdc-menu-trigger') || button.ariaExpanded === "true";
    }
    if (!img?.gwbRetry || stop) return true;
    const {button, before} = img.gwbRetry;
    const menu = [document.getElementById(button.getAttribute("aria-controls") || ""), ...query('[role=menu],.mat-mdc-menu-panel').filter(el => !before.includes(el))].find(visible);
    if (!menu) return false;
    const matches = [...menu.querySelectorAll('[role=menuitem],[role=menuitemradio],button')].filter(el =>
      visible(el) && !el.disabled && el.ariaDisabled !== "true" &&
      [label(el), ...el.innerText.split("\n")].some(name => retryName.test(name.trim())));
    if (matches.length !== 1) throw Error("Gemini chưa hiển thị mục Thử lại cho phản hồi này.");
    matches[0].click();
    delete img.gwbRetry;
    return true;
  }
  if (operation === "read") {
    const messageSelector = allTurns;
    const messages = [...document.querySelectorAll(messageSelector)].filter(el =>
      !el.parentElement.closest(messageSelector) && !el.closest("[hidden],[aria-hidden=true]") &&
      (el.getClientRects().length || getComputedStyle(el).display === "contents"));
    // Keep the remote viewport on the newest reply so Gemini mounts deferred image cards.
    const latest = messages.at(-1);
    const lastUser = messages.findLast(el => el.matches(userTurn));
    const loadingCard = chatGPT && query('[data-testid="image-gen-loading-game-board"],[aria-busy=true][aria-label]').filter(el =>
      !el.closest(userTurn + ",nav,aside,[role=dialog]") && lastUser &&
      (lastUser.compareDocumentPosition(el) & Node.DOCUMENT_POSITION_FOLLOWING) &&
      (el.dataset.testid === "image-gen-loading-game-board" || /^(?:generating|creating) (?:an? )?image|^đang (?:tạo|vẽ) (?:hình )?ảnh/i.test(label(el)))).at(-1);
    const imageContainer = aiStudio ? "ms-chat-turn .model ms-image-chunk" : 'generated-image,single-image,[data-test-id*="generated-image"],[data-testid="generated-image-gallery"]';
    const tail = query(imageContainer).filter(el => !el.parentElement.closest(imageContainer)).at(-1);
    const imageIsLast = tail && (!latest || latest.contains(tail) || (latest.compareDocumentPosition(tail) & Node.DOCUMENT_POSITION_FOLLOWING));
    const newest = loadingCard || (imageIsLast ? tail : latest);
    if (newest) {
      const history = newest.closest("infinite-scroller,[role=log],.chat-history,[data-app-action-timeline-scroll]");
      if (history && history.scrollHeight - history.scrollTop - history.clientHeight > 2) history.scrollTop = history.scrollHeight;
      const r = newest.getBoundingClientRect();
      if (r.bottom > innerHeight || r.bottom <= 0) newest.scrollIntoView({block:"end", behavior:"instant"});
      if (newest.matches('img[loading="lazy"]')) newest.loading = "eager";
      for (const img of newest.querySelectorAll('img[loading="lazy"]')) img.loading = "eager";
    }
    let userCount = 0, turnKey = "", textTask = false;
    const turns = messages.map((el, index) => {
      const user = el.matches(userTurn);
      if (user && !(aiStudio && messages[index - 1]?.matches(userTurn))) {
        userCount++;
        turnKey = el.closest(".conversation-container[id], [data-turn-id]")?.getAttribute("data-turn-id") ||
          el.closest(".conversation-container[id]")?.id || el.closest("[data-turn-key]")?.dataset.turnKey || String(userCount);
      }
      const content = (aiStudio && (el.querySelector("ms-text-chunk") || el.querySelector(".turn-content"))) ||
        el.querySelector(
          user
            ? ".query-text,[data-test-id=user-query],.user-prompt-container,ms-text-chunk"
            : "message-content,.markdown,[data-message-content],ms-text-chunk"
        ) || el;
      // A web reply can span several Markdown blocks separated by provider controls.
      const blocks = !user && !textTask ? [...el.querySelectorAll("message-content,.markdown,[data-message-content]")].filter(node => {
        const parent = node.parentElement.closest("message-content,.markdown,[data-message-content]");
        return !parent || !el.contains(parent);
      }) : [];
      const copy = document.createElement("div");
      for (const block of blocks.length ? blocks : [content]) copy.append(block.cloneNode(true));
      copy
        .querySelectorAll(
          "button,mat-icon,svg,img,generated-image,.cdk-visually-hidden,[aria-hidden=true],[hidden],script,style,iframe,form,template"
        )
        .forEach((n) => n.remove());
      let markup="";
      if (!user && !textTask && index>=messages.length-80 && copy.textContent.length<=32000 &&
          copy.querySelector("h1,h2,h3,h4,h5,h6,strong,b,em,i,s,del,ul,ol,pre,code,blockquote,table,a[href],hr,sup,sub")) {
        // Only transfer formatting. Keep provider IDs, styles and other account/UI metadata in Chrome.
        for (const node of copy.querySelectorAll("*")) {
          if (node.tagName==="A" && node.getAttribute("href") && !node.getAttribute("href").startsWith("#"))
            node.setAttribute("href",node.href);
          for (const name of node.getAttributeNames()) {
            if (!(node.tagName==="A" && name==="href") && !(node.tagName==="OL" && name==="start")) node.removeAttribute(name);
          }
        }
        markup=copy.innerHTML;
        if (markup.length>128000) markup="";
      }
      copy.querySelectorAll("br,p,li,pre,div").forEach((n) => n.append("\n"));
      let message = copy.textContent.trim().replace(/\n{3,}/g, "\n\n");
      if (aiStudio && user && content.querySelector("ms-image-chunk") && !el.querySelector("ms-text-chunk")) message = "";
      const suffix = user && suffixOf(message);
      if (suffix) message = message.slice(0,-suffix.length).trimEnd();
      if (user) textTask = /^\[(?:OCR|Translate|Typeset) [\w-]+\]/.test(message);
      return {
        turnKey, userIndex: userCount,
        role: user ? "user" : "assistant",
        ...(suffix === knownInstructions[0] && {imageRequested:true}),
        ...(aiStudio && !user && /permission denied\. please check your account permissions and project settings\./i.test(el.innerText) && {error:"aiStudioPermission"}),
        text: message.slice(0, textTask ? 300000 : 32000),
        ...(markup && {markup}),
        images: []
      };
    });
    for (const img of images) {
      let turn = turns[messages.findIndex((el) => el.contains(img))];
      if (!turn) {
        const previous = messages.findLastIndex(el => el.compareDocumentPosition(img) & Node.DOCUMENT_POSITION_FOLLOWING);
        turn = { turnKey: turns[previous]?.turnKey, userIndex: turns[previous]?.userIndex, role: "assistant", text: "", images: [] };
        turns.push(turn);
      }
      turn.images.push({ key: imageKey(img), width: img.naturalWidth, height: img.naturalHeight });
      if (!turn.retryKey && retryControl(img)) turn.retryKey = imageKey(img);
    }
    // Some ChatGPT layouts offer image editing but no native retry control.
    const lastImageTurn = turns.findLast(t => t.role === "assistant" && t.images.length);
    if (chatGPT && lastImageTurn && lastImageTurn.userIndex === userCount && !lastImageTurn.retryKey) {
      const prompt = turns.find(t => t.role === "user" && t.userIndex === userCount)?.text;
      if (prompt) {
        lastImageTurn.retryKey = lastImageTurn.images[0].key;
        lastImageTurn.retryPrompt = prompt;
      }
    }
    const imageReady = turns.some(turn => turn.role === "assistant" && turn.userIndex === userCount && turn.images.length);
    const imagePending = !imageReady && (!!loadingCard || (!!imageIsLast &&
      (!tail.querySelector("img") || [...tail.querySelectorAll("img")].some(img => !img.complete || !img.currentSrc))));
    let imageProgress;
    if (imagePending && loadingCard) {
      const root = loadingCard.dataset.testid === "image-gen-loading-game-board" ? loadingCard.parentElement : loadingCard;
      for (const el of [...root.querySelectorAll("span,[role=progressbar],progress")].filter(visible)) {
        const pct = el.textContent.trim().match(/^(\d+(?:[.,]\d+)?)\s*%$/);
        const value = pct ? Number(pct[1].replace(",", ".")) : NaN;
        if (value >= 0 && value <= 100) { imageProgress = value; break; }
      }
    }
    const email = accountEmail();
    const gate = aiStudio && query("mat-dialog-container,[role=alert],ms-prompt-input-wrapper,ms-prompt-box").find(el =>
      /(?:link|select|choose|use|require)(?:s|d)? (?:a |an )?paid (?:api )?key|paid (?:api )?key (?:is )?required|billing (?:is )?required/i.test(el.innerText));
    const providerNotice = gate ? "AI Studio yêu cầu dự án hoặc API key trả phí. Mở Theo dõi Gemini trong Chrome để xem yêu cầu của Google." : "";
    const signedOut = !email && query("a,button").some(el => !el.closest(allTurns) &&
      /^(?:sign in|log in|đăng nhập)$/i.test((el.getAttribute("aria-label") || el.innerText).trim()));
    // AI Studio can split the media and text of one user message across consecutive chunks.
    if (aiStudio) {
      for (let i = turns.length - 1; i > 0; i--) {
        const chunk = turns[i], prev = turns[i - 1];
        if (chunk.role === "user" && prev.role === "user" && chunk.userIndex === prev.userIndex) {
          prev.text = [prev.text, chunk.text].filter(Boolean).join("\n");
          turns.splice(i, 1);
        }
      }
    }
    const recent = turns.slice(-80);
    const draft = draftText();
    const draftMarker = draft.match(/^\[Clear text [a-f0-9]{32}\](?: \([a-f0-9-]{36}\))?(?=\s|$)/)?.[0];
    const returnedClearDraft = !stop && draftMarker && !recent.some(t => t.role === "user" && t.text.startsWith(draftMarker)) ? draftMarker : "";
    const suffix = suffixOf(draft);
    const resumePrompt = !signedOut && !recent.length && (location.pathname === "/" || /\/(?:app|prompts\/new_chat)\/?$/.test(location.pathname)) && suffix ? draft.slice(0,-suffix.length).trimEnd() : "";
    document.gwbChatDocument ||= crypto.randomUUID();
    return { path: location.pathname, documentId: document.gwbChatDocument, providerNotice, ready: !!editor && !gate && !signedOut, busy: stop || (!!loadingCard && !imageReady), imagePending, imageProgress, email, signedOut, currentModel, userCount, imageCount: recent.reduce((n,t) => n+t.images.length, 0), turns: recent, hasTranscript: recent.some(t => t.text || t.images.length), hasDraft: !!draft || !!query("[data-composer-attachments] .composer-attachment-surface[role=button],ms-prompt-box .prompt-media-item-container,ms-prompt-input-wrapper ms-file-chunk,ms-prompt-box ms-file-chunk,ms-prompt-input-wrapper ms-image-chunk,ms-prompt-box ms-image-chunk,input-area-v2 .file-preview-container, .text-input-field .file-preview-container").length, resumePrompt, returnedClearDraft };
  }
  if (operation === "source" || operation === "download" || operation === "copy" || operation === "thumbnail") {
    const img = images.find((img) => imageKey(img) === key);
    if (!img) throw Error("Ảnh đã thay đổi. Hãy chọn lại ảnh trong cuộc trò chuyện.");
    if (operation === "thumbnail") {
      if (!img.naturalWidth || !img.naturalHeight) return "";
      const canvas=document.createElement("canvas"),scale=Math.min(1,384/Math.max(img.naturalWidth,img.naturalHeight));
      canvas.width=Math.max(1,Math.round(img.naturalWidth*scale));
      canvas.height=Math.max(1,Math.round(img.naturalHeight*scale));
      try {
        canvas.getContext("2d").drawImage(img,0,0,canvas.width,canvas.height);
        return canvas.toDataURL("image/webp",0.74);
      } catch {return "";}
    }
    if (operation !== "source") {
      const copying = operation === "copy";
      const actionPattern = copying ? /copy image|sao chép (hình )?ảnh/i : /download|tải[^\n]*xuống/i;
      const buttonLabel = (button) => (label(button) || button.innerText || "").trim();
      const copy = (button) => {
        const cb = navigator.clipboard;
        if (!cb?.write || Object.hasOwn(cb, "write")) return "";
        return new Promise((resolve) => {
          let done = false;
          function finish(data) {
            if (done) return;
            done = true;
            clearTimeout(timer);
            if (cb.write === intercept) delete cb.write;
            resolve(data);
          }
          const timer = setTimeout(() => finish(""), 2200);
          const write = cb.write.bind(cb);
          async function intercept(items) {
            const item = items.length === 1 && items[0],
              type = item?.types?.find((t) => /^image\/(png|jpeg|webp)$/.test(t));
            if (!type) return write(items);
            if (cb.write === intercept) delete cb.write;
            try {
              const blob = await item.getType(type);
              if (!blob.size || blob.size > 67108864) {
                finish("");
                return;
              }
              const reader = new FileReader();
              reader.onload = () => finish(reader.result.split(",")[1]);
              reader.onerror = () => finish("");
              reader.readAsDataURL(blob);
            } catch {
              finish("");
            }
          }
          try {
            Object.defineProperty(cb, "write", { configurable: true, value: intercept });
            button.click();
          } catch {
            finish("");
          }
        });
      };
      const trigger = (button) => copying ? copy(button) : (button.click(), true);
      const retryUntil = img.gwbActionRetry || (img.gwbActionRetry = Date.now() + 1500);
      for (
        let node = img.parentElement;
        node && node !== document.body;
        node = node.parentElement
      ) {
        if (images.filter((image) => node.contains(image)).length !== 1) break;
        const matches = [...node.querySelectorAll("button,[role=button]")].filter((button) =>
          visible(button) && actionPattern.test(buttonLabel(button))
        );
        if (matches.length === 1) {
          delete img.gwbActionRetry;
          return trigger(matches[0]);
        }
        const more = [...node.querySelectorAll("button,[role=button]")].filter((button) =>
          visible(button) && /more options|show more options|thêm (tùy chọn|lựa chọn)|tùy chọn khác/i.test(buttonLabel(button))
        );
        if (!matches.length && more.length === 1) {
          delete img.gwbActionRetry;
          more[0].click();
          const deadline = Date.now() + 1500;
          return new Promise((resolve) => {
            const choose = () => {
              const menus = [...document.querySelectorAll("[role=menu],[role=listbox],.mat-menu-panel,.mat-mdc-menu-panel")].filter(visible);
              const items = menus.flatMap((menu) => [...menu.querySelectorAll("button,[role=button],[role=menuitem],[role=option]")])
                .filter((button) => visible(button) && actionPattern.test(buttonLabel(button)));
              if (items.length === 1) {
                Promise.resolve(trigger(items[0])).then(resolve);
              } else if (Date.now() < deadline) {
                setTimeout(choose, 25);
              } else {
                resolve(false);
              }
            };
            choose();
          });
        }
      }
      if (Date.now() < retryUntil) return new Promise((resolve) => setTimeout(() => resolve(studio(operation, key, text, path, instruction, knownInstructions)), 25));
      delete img.gwbActionRetry;
      return copying ? "" : false;
    }
    return img.currentSrc;
  }
  if (location.pathname !== path || !editor || stop)
    throw Error("Cuộc trò chuyện đã thay đổi hoặc Gemini đang trả lời.");
  const draft = draftText(), prompt = normalize(text);
  const fullDraft = instruction ? draft.endsWith(instruction) && draft.slice(0, -instruction.length).trimEnd() === prompt : draft === prompt;
  if (operation === "focus") {
    const previous = editor.gwbDraftConflict;
    if (key && (!previous || previous.key !== key || previous.draft !== draft || previous.text !== text || previous.path !== path))
      return {changed:true};
    if (!key && draft && draft !== prompt && !fullDraft) {
      const conflict = crypto.randomUUID();
      editor.gwbDraftConflict = {key:conflict, draft, text, path};
      return {conflict};
    }
    delete editor.gwbDraftConflict;
    editor.focus();
    if (document.activeElement !== editor) throw Error("Ô soạn Gemini chưa sẵn sàng.");
    if (fullDraft) return {};
    const complete = text.trimEnd() + (instruction ? "\n\n" + instruction : "");
    const replace = !!key || (!draft && (editor.value ?? editor.textContent).includes("\u200b"));
    if (!draft && !replace) return {insert:complete};
    if (editor.isContentEditable) {
      const selection = window.getSelection();
      selection.selectAllChildren(editor);
      if (!replace) selection.collapseToEnd();
    } else editor.setSelectionRange(replace ? 0 : editor.value.length, editor.value.length);
    return {insert:replace ? complete : "\n\n" + instruction};
  }
  const send = buttons.find(
    (el) =>
      el.matches(aiStudio ? "ms-prompt-box button.ctrl-enter-submits,ms-run-button button.ctrl-enter-submits,ms-run-button button[type=submit],ms-run-button button.run-button,button.run-button[aria-label^=Run i],button[aria-label=Run i]" : '[data-test-id="send-button"],[data-testid="send-button"],[data-composer-send],button.send-button') ||
      /^(send(?:$| (message|prompt))|submit|gửi(?:$| (tin nhắn|câu lệnh|lời nhắc)))/i.test(label(el))
  );
  if (!send || send.disabled || send.getAttribute("aria-disabled") === "true" || !fullDraft)
    return false;
  send.click();
  return true;
});
