package cli

import (
	"encoding/json"
	"strconv"
)

// The scripts below run inside the page. Values from the command line enter
// them only as JSON literals.

const elementsScript = `[...document.querySelectorAll('a,button,input,textarea,select,summary,[role=button],[role=link],[contenteditable]')]
  .filter(el => el.getClientRects().length).slice(0, 80).map(el => {
    const box = el.getBoundingClientRect();
    const name = (el.getAttribute('aria-label') || el.placeholder || el.innerText || el.value || el.title || '').trim().replace(/\s+/g, ' ').slice(0, 60);
    return el.tagName.toLowerCase() + (el.type ? '[' + el.type + ']' : '') + ' "' + name + '" at ' + Math.round(box.left + box.width / 2) + ',' + Math.round(box.top + box.height / 2);
  }).join('\n')`

// locateScript finds an element by selector or visible text, scrolls it into
// view and returns the centre of its box in viewport coordinates.
func locateScript(where locator, fill bool) string {
	return `(() => {
    const text = ` + literal(where.text, where.text != "") + `;
    const selector = ` + literal(where.selector, where.selector != "") + `;
    const fill = ` + strconv.FormatBool(fill) + `;
    const label = el => (el.getAttribute('aria-label') || el.placeholder || el.innerText || el.value ||
      [...(el.labels ?? [])].map(label => label.innerText).join(' ') || el.title || el.alt || '').trim().replace(/\s+/g, ' ');
    const visible = el => el.getClientRects().length && getComputedStyle(el).visibility === 'visible' && !el.closest('[inert]');
    let element;
    if (selector) element = document.querySelector(selector);
    else {
      const wanted = text.trim().toLowerCase();
      const candidates = [...document.querySelectorAll(fill
        ? 'input,textarea,select,[contenteditable]'
        : 'a,button,input,textarea,select,summary,[role=button],[role=link],[role=tab],[role=menuitem],[contenteditable],[onclick]')]
        .filter(el => visible(el) && label(el).toLowerCase() === wanted);
      if (candidates.length > 1) throw new Error('Multiple visible elements match. Use a selector or screenshot coordinates.');
      [element] = candidates;
    }
    if (!element || !visible(element)) return null;
    element.scrollIntoView({ behavior: 'instant', block: 'nearest', inline: 'nearest' });
    const box = element.getBoundingClientRect();
    const x = (Math.max(0, box.left) + Math.min(innerWidth, box.right)) / 2;
    const y = (Math.max(0, box.top) + Math.min(innerHeight, box.bottom)) / 2;
    if (!element.contains(document.elementFromPoint(x, y))) throw new Error('The target is covered or outside the viewport.');
    return { x, y, date: element.matches('input[type=date]') };
  })()`
}

func openDatePickerScript(at point) string {
	return `(() => {
    const field = document.activeElement;
    if (!field.matches('input[type=date]:enabled:not([readonly])') ||
        !field.contains(document.elementFromPoint(` + formatNumber(at.X) + `, ` + formatNumber(at.Y) + `))) return false;
    if (!field.matches(':open')) field.showPicker();
    return field.matches(':open');
  })()`
}

func focusedFieldScript(at point) string {
	return `(() => {
    const field = document.activeElement;
    const hit = document.elementFromPoint(` + formatNumber(at.X) + `, ` + formatNumber(at.Y) + `);
    if (!hit || !field.contains(hit)) return false;
    if (field.isContentEditable) return true;
    return field.matches('textarea:enabled:not([readonly]), input:enabled:not([readonly])') &&
      !['button','checkbox','file','hidden','image','radio','range','reset','submit','color'].includes(field.type);
  })()`
}

// setDateScript sets a focused date field through its value setter and the
// events a person's edit fires. It returns false when no date field has focus.
func setDateScript(value string) string {
	return `(() => {
    const field = document.activeElement;
    if (!field?.matches('input[type=date]')) return false;
    if (field.disabled || field.readOnly) throw new Error('The date field cannot be edited.');
    const value = ` + literal(value, true) + `;
    const probe = document.createElement('input');
    probe.type = 'date';
    probe.value = value;
    if (value && probe.value !== value) throw new Error('Invalid date. Use YYYY-MM-DD.');
    if (field.value !== value) {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(field, value);
      field.dispatchEvent(new Event('input', { bubbles: true, composed: true }));
      field.dispatchEvent(new Event('change', { bubbles: true }));
    }
    if (field.value !== value) throw new Error('The page rejected the date.');
    return true;
  })()`
}

// literal is value as a JavaScript string literal, or null when absent.
func literal(value string, present bool) string {
	if !present {
		return "null"
	}
	encoded, _ := json.Marshal(value)
	return string(encoded)
}
