import assert from "node:assert/strict";
import test from "node:test";
import {
  SEARCHABLE_CLIP_SETTINGS,
  applySwitchSettingValue,
  isSwitchSettingDisabled,
  getSearchableSliderPercent,
  isSearchableSliderSetting,
  settingMatchesSearch,
  sliderPercentToStrength,
  strengthToSliderPercent,
} from "../node_modules/.cache/cs2-highlight-tool-backend-tests/domains/settings/settings-schema.js";
import { createDefaultClipSettings } from "../node_modules/.cache/cs2-highlight-tool-backend-tests/domains/settings/settings-state.js";

function itemByKey(key) {
  const item = SEARCHABLE_CLIP_SETTINGS.find((entry) => entry.key === key);
  assert.ok(item, `setting ${key} should be searchable`);
  return item;
}

test("the flash slider is a percent view over the persisted 0..1 strength", () => {
  const item = itemByKey("noflash_strength");
  assert.equal(item.kind, "slider");
  assert.equal(isSearchableSliderSetting(item), true);
  assert.equal(item.min, 0);
  assert.equal(item.max, 100);

  const settings = { ...createDefaultClipSettings(), noflash_strength: 0.35 };
  assert.equal(getSearchableSliderPercent(settings, item), 35);

  // The persisted value stays the HLAE strength, never the percent.
  assert.equal(sliderPercentToStrength(getSearchableSliderPercent(settings, item)), 0.35);
  assert.equal(sliderPercentToStrength(100), 1);
  assert.equal(sliderPercentToStrength(0), 0);
  assert.equal(sliderPercentToStrength(-20), 0);
  assert.equal(sliderPercentToStrength(140), 1);
  assert.equal(sliderPercentToStrength(Number.NaN), 0);
});

test("out-of-range stored strengths clamp to the slider domain", () => {
  assert.equal(strengthToSliderPercent(-1), 0);
  assert.equal(strengthToSliderPercent(2), 100);
  assert.equal(strengthToSliderPercent(Number.NaN), 0);
  assert.equal(strengthToSliderPercent(0.07), 7);
});

test("every searchable setting key exists on the clip settings contract", () => {
  const defaults = createDefaultClipSettings();
  for (const item of SEARCHABLE_CLIP_SETTINGS) {
    assert.equal(
      Object.prototype.hasOwnProperty.call(defaults, item.key),
      true,
      `defaults are missing ${item.key}`,
    );
  }
  assert.equal(defaults.brand_enabled, true);
  assert.equal(defaults.noflash_strength, 0);
  assert.equal(defaults.left_hand_viewmodel, false);
  assert.equal(defaults.disable_projectile_glow, false);

  const brandItem = itemByKey("brand_enabled");
  assert.equal(brandItem.kind, "switch");
  assert.equal(settingMatchesSearch(brandItem, "启用工具水印", "启用工具水印"), true);
  assert.equal(settingMatchesSearch(brandItem, "水印", "启用工具水印"), true);
});

test("the left-hand viewmodel and projectile glow switches are searchable", () => {
  const viewmodel = itemByKey("left_hand_viewmodel");
  assert.equal(viewmodel.kind, "switch");
  assert.equal(settingMatchesSearch(viewmodel, "左手持枪视角", "左手持枪视角"), true);
  assert.equal(settingMatchesSearch(viewmodel, "viewmodel", "左手持枪视角"), true);

  const glow = itemByKey("disable_projectile_glow");
  assert.equal(glow.kind, "switch");
  assert.equal(settingMatchesSearch(glow, "关闭所有道具发光", "关闭所有道具发光"), true);
  assert.equal(settingMatchesSearch(glow, "mirv_glow", "关闭所有道具发光"), true);
});

test("the kill-feed block and POV switches stay mutually exclusive", () => {
  const settings = createDefaultClipSettings();
  settings.block_kill_feed = true;
  settings.pov_kill_feed_only = true;

  applySwitchSettingValue(settings, "pov_kill_feed_only", true);
  assert.equal(settings.pov_kill_feed_only, true);
  assert.equal(settings.block_kill_feed, false);

  applySwitchSettingValue(settings, "block_kill_feed", true);
  assert.equal(settings.block_kill_feed, true);
  assert.equal(settings.pov_kill_feed_only, false);

  // Turning a switch off never flips the other one.
  settings.pov_kill_feed_only = true;
  applySwitchSettingValue(settings, "block_kill_feed", false);
  assert.equal(settings.block_kill_feed, false);
  assert.equal(settings.pov_kill_feed_only, true);

  // Unrelated switches pass through untouched.
  applySwitchSettingValue(settings, "sky_blackout", true);
  assert.equal(settings.sky_blackout, true);
  assert.equal(settings.pov_kill_feed_only, true);
});

test("POV switches disable conflicting options without changing their values", () => {
  const hlae = "hlae_pov_enabled";
  const hud = "pov_hud_enabled";
  const radar = "pov_radar_enabled";
  const settings = createDefaultClipSettings();
  const toggle = (key, value) => applySwitchSettingValue(settings, key, value);
  function check(disabled) {
    for (const key of [hlae, hud, radar]) {
      assert.equal(isSwitchSettingDisabled(settings, key), disabled.includes(key));
      if (disabled.includes(key)) {
        const before = { ...settings };
        toggle(key, true);
        assert.deepEqual(settings, before);
      }
    }
  }
  toggle(hud, false);
  check([]);
  toggle(hlae, true);
  check([hud, radar]);
  toggle(hlae, false);
  check([]);
  toggle(hud, true);
  check([hlae]);
  toggle(radar, true);
  assert.ok(settings[hud] && settings[radar]);
  check([hlae]);
  toggle(hud, false);
  check([hlae]);
  toggle(radar, false);
  check([]);
});
