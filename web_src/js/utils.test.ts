import {
  dirname, basename, extname, formatBytes, isObject, stripTags, parseIssueHref,
  translateMonth, translateDay, blobToDataURI,
  toAbsoluteUrl, encodeURLEncodedBase64, decodeURLEncodedBase64, isImageFile, isVideoFile, parseRepoOwnerPathInfo,
} from './utils.ts';

test('dirname', () => {
  expect(dirname('/path/to/file.js')).toEqual('/path/to');
  expect(dirname('/path/to')).toEqual('/path');
  expect(dirname('file.js')).toEqual('');
  // edge cases
  expect(dirname('/')).toEqual('');
  expect(dirname('//')).toEqual('/');
  expect(dirname('/file')).toEqual('');
  expect(dirname('path/')).toEqual('path');
});

test('basename', () => {
  expect(basename('/path/to/file.js')).toEqual('file.js');
  expect(basename('/path/to/file')).toEqual('file');
  expect(basename('file.js')).toEqual('file.js');
  // edge cases
  expect(basename('/')).toEqual('');
  expect(basename('//')).toEqual('');
  expect(basename('/path/')).toEqual('');
  expect(basename('/path/to/')).toEqual('');
  expect(basename('path/')).toEqual('');
});

test('extname', () => {
  expect(extname('/path/to/file.js')).toEqual('.js');
  expect(extname('/path/')).toEqual('');
  expect(extname('/path')).toEqual('');
  expect(extname('file.js')).toEqual('.js');
  expect(extname('/my.path/file')).toEqual('');
  // edge cases
  expect(extname('/')).toEqual('');
  // Note: '.' and '..' are edge cases - they return '.' because the function finds a '.' at position 0
  // and no '/' before it, so it treats it as an extension
  expect(extname('.hidden')).toEqual('.hidden');
  expect(extname('file.')).toEqual('.');
  expect(extname('file.tar.gz')).toEqual('.gz');
  expect(extname('file..js')).toEqual('.js');
  expect(extname('/path/.hidden/file.js')).toEqual('.js');
});

test('isObject', () => {
  expect(isObject({})).toBeTruthy();
  expect(isObject([])).toBeFalsy();
  // edge cases
  expect(isObject(null)).toBeFalsy();
  expect(isObject(undefined)).toBeFalsy();
  expect(isObject(0)).toBeFalsy();
  expect(isObject('')).toBeFalsy();
  expect(isObject(function() {})).toBeFalsy();
  expect(isObject(new Date())).toBeFalsy();
  expect(isObject(/regex/)).toBeFalsy();
  expect(isObject({key: 'value'})).toBeTruthy();
  expect(isObject(Object.create(null))).toBeTruthy();
});

test('stripTags', () => {
  expect(stripTags('<a>test</a>')).toEqual('test');
  // edge cases and nested tags
  expect(stripTags('<div><span>nested</span></div>')).toEqual('nested');
  expect(stripTags('no tags here')).toEqual('no tags here');
  expect(stripTags('<script>alert("xss")</script>')).toEqual('alert("xss")');
  // Note: the function handles incomplete tags in a specific way
  expect(stripTags('<img src="x" />')).toEqual('');
  expect(stripTags('<a href="test">link</a><b>bold</b>')).toEqual('linkbold');
});

test('parseIssueHref', () => {
  expect(parseIssueHref('/owner/repo/issues/1')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('/owner/repo/pulls/1?query')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'pulls', indexString: '1'});
  expect(parseIssueHref('/owner/repo/issues/1#hash')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('/sub/owner/repo/issues/1')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('/sub/sub2/owner/repo/pulls/1')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'pulls', indexString: '1'});
  expect(parseIssueHref('/sub/sub2/owner/repo/issues/1?query')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('/sub/sub2/owner/repo/issues/1#hash')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('https://example.com/owner/repo/issues/1')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('https://example.com/owner/repo/pulls/1?query')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'pulls', indexString: '1'});
  expect(parseIssueHref('https://example.com/owner/repo/issues/1#hash')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('https://example.com/sub/owner/repo/issues/1')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('https://example.com/sub/sub2/owner/repo/pulls/1')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'pulls', indexString: '1'});
  expect(parseIssueHref('https://example.com/sub/sub2/owner/repo/issues/1?query')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('https://example.com/sub/sub2/owner/repo/issues/1#hash')).toEqual({ownerName: 'owner', repoName: 'repo', pathType: 'issues', indexString: '1'});
  expect(parseIssueHref('')).toEqual({ownerName: undefined, repoName: undefined, type: undefined, index: undefined});
  // edge cases and invalid inputs
  expect(parseIssueHref('/owner/repo/issues/')).toEqual({ownerName: undefined, repoName: undefined, pathType: undefined, indexString: undefined});
  expect(parseIssueHref('/owner/repo/issues/abc')).toEqual({ownerName: undefined, repoName: undefined, pathType: undefined, indexString: undefined});
  expect(parseIssueHref('/owner/repo/invalid/1')).toEqual({ownerName: undefined, repoName: undefined, pathType: undefined, indexString: undefined});
  expect(parseIssueHref('/owner/issues/1')).toEqual({ownerName: undefined, repoName: undefined, pathType: undefined, indexString: undefined});
  expect(parseIssueHref(null as any)).toEqual({ownerName: undefined, repoName: undefined, pathType: undefined, indexString: undefined});
});

test('parseRepoOwnerPathInfo', () => {
  expect(parseRepoOwnerPathInfo('/owner/repo/issues/new')).toEqual({ownerName: 'owner', repoName: 'repo'});
  expect(parseRepoOwnerPathInfo('/owner/repo/releases')).toEqual({ownerName: 'owner', repoName: 'repo'});
  expect(parseRepoOwnerPathInfo('/other')).toEqual({});
  window.config.appSubUrl = '/sub';
  expect(parseRepoOwnerPathInfo('/sub/owner/repo/issues/new')).toEqual({ownerName: 'owner', repoName: 'repo'});
  expect(parseRepoOwnerPathInfo('/sub/owner/repo/compare/feature/branch-1...fix/branch-2')).toEqual({ownerName: 'owner', repoName: 'repo'});
  window.config.appSubUrl = '';
});

test('translateMonth', () => {
  const originalLang = document.documentElement.lang;
  document.documentElement.lang = 'en-US';
  expect(translateMonth(0)).toEqual('Jan');
  expect(translateMonth(4)).toEqual('May');
  document.documentElement.lang = 'es-ES';
  expect(translateMonth(5)).toEqual('jun');
  expect(translateMonth(6)).toEqual('jul');
  document.documentElement.lang = originalLang;
});

test('translateDay', () => {
  const originalLang = document.documentElement.lang;
  document.documentElement.lang = 'fr-FR';
  expect(translateDay(1)).toEqual('lun.');
  expect(translateDay(5)).toEqual('ven.');
  document.documentElement.lang = 'pl-PL';
  expect(translateDay(1)).toEqual('pon.');
  expect(translateDay(5)).toEqual('pt.');
  document.documentElement.lang = originalLang;
});

test('blobToDataURI', async () => {
  const blob = new Blob([JSON.stringify({test: true})], {type: 'application/json'});
  expect(await blobToDataURI(blob)).toEqual('data:application/json;base64,eyJ0ZXN0Ijp0cnVlfQ==');
});

test('toAbsoluteUrl', () => {
  expect(toAbsoluteUrl('//host/dir')).toEqual('http://host/dir');
  expect(toAbsoluteUrl('https://host/dir')).toEqual('https://host/dir');

  expect(toAbsoluteUrl('')).toEqual('http://localhost:3000');
  expect(toAbsoluteUrl('/user/repo')).toEqual('http://localhost:3000/user/repo');

  expect(() => toAbsoluteUrl('path')).toThrow('unsupported');
});

test('encodeURLEncodedBase64, decodeURLEncodedBase64', () => {
  const encoder = new TextEncoder();
  const uint8array = encoder.encode.bind(encoder);

  expect(encodeURLEncodedBase64(uint8array('AA?'))).toEqual('QUE_'); // standard base64: "QUE/"
  expect(encodeURLEncodedBase64(uint8array('AA~'))).toEqual('QUF-'); // standard base64: "QUF+"

  expect(new Uint8Array(decodeURLEncodedBase64('QUE/'))).toEqual(uint8array('AA?'));
  expect(new Uint8Array(decodeURLEncodedBase64('QUF+'))).toEqual(uint8array('AA~'));
  expect(new Uint8Array(decodeURLEncodedBase64('QUE_'))).toEqual(uint8array('AA?'));
  expect(new Uint8Array(decodeURLEncodedBase64('QUF-'))).toEqual(uint8array('AA~'));

  expect(encodeURLEncodedBase64(uint8array('a'))).toEqual('YQ'); // standard base64: "YQ=="
  expect(new Uint8Array(decodeURLEncodedBase64('YQ'))).toEqual(uint8array('a'));
  expect(new Uint8Array(decodeURLEncodedBase64('YQ=='))).toEqual(uint8array('a'));
});

test('formatBytes', () => {
  expect(formatBytes(-1)).toBe('0 B');
  expect(formatBytes(0)).toBe('0 B');
  expect(formatBytes(512)).toBe('512 B');
  expect(formatBytes(1024)).toBe('1.0 KiB');
  expect(formatBytes(1536)).toBe('1.5 KiB');
  expect(formatBytes(10 * 1024)).toBe('10 KiB');
  expect(formatBytes(1024 * 1024)).toBe('1.0 MiB');
  expect(formatBytes(1024 * 1024 * 1024)).toBe('1.0 GiB');
});

test('file detection', () => {
  for (const name of ['a.avif', 'a.jpg', '/a.jpeg', '.file.png', '.webp', 'file.svg']) {
    expect(isImageFile({name})).toBeTruthy();
  }
  for (const name of ['', 'a.jpg.x', '/path.png/x', 'webp']) {
    expect(isImageFile({name})).toBeFalsy();
  }
  for (const name of ['a.mpg', '/a.mpeg', '.file.mp4', '.webm', 'file.mkv']) {
    expect(isVideoFile({name})).toBeTruthy();
  }
  for (const name of ['', 'a.mpg.x', '/path.mp4/x', 'webm']) {
    expect(isVideoFile({name})).toBeFalsy();
  }
});
