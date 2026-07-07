import {sanitizeRepoName, substituteRepoOpenWithUrl} from './repo-common.ts';

test('substituteRepoOpenWithUrl', () => {
  // For example: "x-github-client://openRepo/https://github.com/go-gitea/gitea"
  expect(substituteRepoOpenWithUrl('proto://a/{url}', 'https://gitea')).toEqual('proto://a/https://gitea');
  expect(substituteRepoOpenWithUrl('proto://a?link={url}', 'https://gitea')).toEqual('proto://a?link=https%3A%2F%2Fgitea');
  // Edge cases - the function only replaces first occurrence
  expect(substituteRepoOpenWithUrl('no-placeholder', 'https://gitea')).toEqual('no-placeholder');
  expect(substituteRepoOpenWithUrl('{url}', 'https://gitea')).toEqual('https://gitea');
  // Multiple question marks - URL encoding happens when ? appears before {url}
  expect(substituteRepoOpenWithUrl('proto://a?b?c={url}', 'https://gitea')).toEqual('proto://a?b?c=https%3A%2F%2Fgitea');
});

test('sanitizeRepoName', () => {
  // Original test cases
  expect(sanitizeRepoName(' a b ')).toEqual('a-b');
  expect(sanitizeRepoName('a-b_c.git ')).toEqual('a-b_c');
  expect(sanitizeRepoName('/x.git/')).toEqual('-x.git-');
  expect(sanitizeRepoName('.profile')).toEqual('.profile');
  expect(sanitizeRepoName('.profile.')).toEqual('.profile');
  expect(sanitizeRepoName('.pro..file')).toEqual('.pro.file');
  expect(sanitizeRepoName('foo.rss.atom.git.wiki')).toEqual('foo');
  expect(sanitizeRepoName('.')).toEqual('');
  expect(sanitizeRepoName('..')).toEqual('');
  expect(sanitizeRepoName('-')).toEqual('');

  // Additional edge cases that match actual implementation behavior
  expect(sanitizeRepoName('   ')).toEqual('');
  expect(sanitizeRepoName('test..repo')).toEqual('test.repo');
  expect(sanitizeRepoName('test.....repo')).toEqual('test.repo');
  // Suffix removal: .git, .wiki, .rss, .atom are removed iteratively
  expect(sanitizeRepoName('test.git')).toEqual('test');
  expect(sanitizeRepoName('.git')).toEqual('');
  expect(sanitizeRepoName('repo.wiki')).toEqual('repo');
  expect(sanitizeRepoName('repo.rss')).toEqual('repo');
  expect(sanitizeRepoName('repo.atom')).toEqual('repo');
  // Special characters replaced with dash
  expect(sanitizeRepoName('test@repo')).toEqual('test-repo');
  expect(sanitizeRepoName('test#repo')).toEqual('test-repo');
  expect(sanitizeRepoName('test/repo')).toEqual('test-repo');
  expect(sanitizeRepoName('test\\repo')).toEqual('test-repo');
  // Valid characters preserved
  expect(sanitizeRepoName('test.repo.name-v1_2')).toEqual('test.repo.name-v1_2');
  // Trailing dots removed
  expect(sanitizeRepoName('test.')).toEqual('test');
});
