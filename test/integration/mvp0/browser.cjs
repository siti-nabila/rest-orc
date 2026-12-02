const fs = require('node:fs');
const assert = require('node:assert/strict');

async function verify() {
  let stage = 'launch';
  let browser;
  try {
    const input = JSON.parse(fs.readFileSync(0, 'utf8'));
    const {chromium} = require(input.Playwright);
    browser = await chromium.launch({executablePath: input.Chromium, timeout: 8000});
    const page = await browser.newPage();
    page.setDefaultTimeout(5000);
    const api = input.API + input.Users;
    const fetchAPI = (url, token) => page.evaluate(async ({url, token}) => {
      const response = await fetch(url, {credentials: 'include', headers: {Authorization: `Bearer ${token}`}});
      const {code, data} = await response.json();
      return {status: response.status, url: response.url, code, data};
    }, {url, token});

    stage = 'allowed page TLS';
    await page.goto(input.Allowed);
    assert.equal(new URL(page.url()).origin, input.Allowed);
    if (input.Phase === 'initial') {
      stage = 'Member denial';
      const member = await fetchAPI(api, input.Member);
      assert.equal(member.url, api);
      assert.equal(member.status, 403);
      assert.equal(member.code, 'FB');
    } else if (input.Phase === 'parity') {
      stage = 'native preflight';
      const cdp = await page.context().newCDPSession(page);
      await cdp.send('Network.enable');
      const preflights = [];
      cdp.on('Network.responseReceived', ({type, response}) => {
        if (type === 'Preflight' && response.url === api) preflights.push(response);
      });
      const first = await fetchAPI(api, input.First);
      assert.ok(preflights.some(({status, headers}) => status === 204 &&
        Object.entries(headers).some(([key, value]) => key.toLowerCase() === 'access-control-allow-origin' && value === input.Allowed)));
      stage = 'direct GET parity';
      const second = await fetchAPI(api, input.Member);
      for (const response of [first, second]) {
        assert.equal(response.url, api);
        assert.equal(response.status, 200);
        assert.equal(response.code, 'SS');
      }
      assert.deepEqual(first.data, second.data);
      stage = 'unlisted page TLS';
      await page.goto(input.Unlisted);
      assert.equal(new URL(page.url()).origin, input.Unlisted);
      stage = 'unlisted CORS';
      assert.equal(await page.evaluate(async ({url, token}) => {
        try {
          await fetch(url, {credentials: 'include', headers: {Authorization: `Bearer ${token}`}});
          return false;
        } catch (err) {
          return err instanceof TypeError;
        }
      }, {url: api, token: input.First}), true);
    } else {
      stage = 'same-bearer denial';
      assert.equal(input.Phase, 'revoked');
      const denied = await fetchAPI(api, input.Member);
      assert.equal(denied.url, api);
      assert.equal(denied.status, 403);
      assert.equal(denied.code, 'FB');
      const me = await fetchAPI(input.API + '/me', input.Member);
      assert.equal(me.status, 200);
      assert.equal(me.code, 'SS');
      assert.notEqual(me.data.permissions['iam.user.read'], true);
    }
    process.stdout.write(JSON.stringify({version: browser.version(), result: 'passed'}));
  } catch {
    process.stdout.write(`FAIL ${stage}\n`);
    process.exitCode = 1;
  } finally {
    if (browser) await browser.close();
  }
}

verify();
