import {isGiteaError, processWindowErrorEvent, showGlobalErrorMessage} from './errors.ts';

beforeEach(() => {
  document.body.innerHTML = '<div class="page-content"></div>';
});

test('isGiteaError', () => {
  expect(isGiteaError('', '')).toBe(true);
  expect(isGiteaError('moz-extension://abc/content.js', '')).toBe(false);
  expect(isGiteaError('safari-extension://abc/content.js', '')).toBe(false);
  expect(isGiteaError('safari-web-extension://abc/content.js', '')).toBe(false);
  expect(isGiteaError('chrome-extension://abc/content.js', '')).toBe(false);
  expect(isGiteaError('https://other-site.com/script.js', '')).toBe(false);
  expect(isGiteaError('http://localhost:3000/some/page', '')).toBe(true);
  expect(isGiteaError('http://localhost:3000/assets/js/index.abc123.js', '')).toBe(true);
  expect(isGiteaError('', `Error\n    at chrome-extension://abc/content.js:1:1`)).toBe(false);
  expect(isGiteaError('', `Error\n    at https://other-site.com/script.js:1:1`)).toBe(false);
  expect(isGiteaError('', `Error\n    at http://localhost:3000/assets/js/index.abc123.js:1:1`)).toBe(true);
  expect(isGiteaError('http://localhost:3000/assets/js/index.js', `Error\n    at chrome-extension://abc/content.js:1:1`)).toBe(false);
});

test('showGlobalErrorMessage', () => {
  showGlobalErrorMessage('test msg 1');
  showGlobalErrorMessage('test msg 2');
  showGlobalErrorMessage('test msg 1'); // duplicated

  expect(document.body.innerHTML).toContain('>test msg 1 (2)<');
  expect(document.body.innerHTML).toContain('>test msg 2<');
  expect(document.querySelectorAll('.js-global-error').length).toEqual(2);
});

test('processWindowErrorEvent renders stack trace in details', () => {
  const error = new Error('boom');
  error.stack = `Error: boom\n    at fn (${window.location.origin}/assets/js/index.js:1:1)`;
  processWindowErrorEvent({error, type: 'error'} as ErrorEvent & PromiseRejectionEvent);
  expect(document.querySelector('.js-global-error summary')!.textContent).toContain('JavaScript error: boom');
  expect(document.querySelector('.js-global-error pre')!.textContent).toContain('/assets/js/index.js:1:1');
});

test('processWindowErrorEvent falls back to message without stack', () => {
  processWindowErrorEvent({
    error: {message: 'script error'}, type: 'error',
    filename: `${window.location.origin}/assets/js/x.js`, lineno: 5, colno: 10,
  } as ErrorEvent & PromiseRejectionEvent);
  const msgText = document.querySelector('.js-global-error .ui.message')!.textContent;
  expect(msgText).toContain('JavaScript error: script error');
  expect(msgText).toContain('@ 5:10');
});

test('errorMessage extracts message from various error types', () => {
  const {errorMessage, errorName} = require('./errors.ts');
  expect(errorMessage(new Error('test error'))).toBe('test error');
  expect(errorMessage({message: 'object message'})).toBe('object message');
  expect(errorMessage('string error')).toBe('string error');
  expect(errorMessage(null)).toBe('null');
  expect(errorMessage(undefined)).toBe('undefined');
  expect(errorName(new Error('test'))).toBe('Error');
  expect(errorName({name: 'CustomError'})).toBe('CustomError');
  expect(errorName({})).toBe('');
});

test('processWindowErrorEvent filters extension errors', () => {
  const {processWindowErrorEvent: procEvent} = require('./errors.ts');
  const error = new Error('extension error');
  error.stack = 'Error: extension error\n    at chrome-extension://abc/content.js:1:1';
  procEvent({
    error,
    type: 'error',
    filename: 'chrome-extension://abc/content.js',
  } as ErrorEvent & PromiseRejectionEvent);
  // Should not show any error message for extension errors
  expect(document.querySelectorAll('.js-global-error').length).toBe(0);
});

test('showGlobalErrorMessage with different message types', () => {
  showGlobalErrorMessage('warning message', 'warning');
  showGlobalErrorMessage('info message', 'info');

  const allMessages = document.body.innerHTML;
  expect(allMessages).toContain('warning message');
  expect(allMessages).toContain('info message');
  expect(allMessages).toContain('ui warning message');
  expect(allMessages).toContain('ui info message');
});

test('processWindowErrorEvent handles promise rejection', () => {
  const error = new Error('async error');
  error.stack = `Error: async error\n    at ${window.location.origin}/assets/js/index.js:1:1`;
  processWindowErrorEvent({error, reason: error, type: 'unhandledrejection'} as ErrorEvent & PromiseRejectionEvent);
  expect(document.querySelector('.js-global-error summary')!.textContent).toContain('JavaScript promise rejection: async error');
});
