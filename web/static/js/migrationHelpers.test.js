import { describe, it, expect } from "vitest";
import {
  buildMigrationEndpoint,
  buildMigrationRequest,
  buildAuthRequestBody,
  isAccountVerified,
  getCookieObject,
  hasValidTokenV2,
} from "./migrationHelpers.js";

describe("buildAuthRequestBody", () => {
  it("builds cookie auth body", () => {
    expect(buildAuthRequestBody("cookie", "token_v2=abc", "", "")).toEqual({
      auth_method: "cookie",
      cookie: "token_v2=abc",
    });
  });
});

describe("isAccountVerified", () => {
  it("checks cookie verification", () => {
    expect(isAccountVerified("cookie", true, false)).toBe(true);
    expect(isAccountVerified("cookie", false, true)).toBe(false);
  });
});

describe("getCookieObject / hasValidTokenV2", () => {
  it("parses cookie pairs", () => {
    const obj = getCookieObject("a=1; token_v2=mytoken; b=2");
    expect(obj.token_v2).toBe("mytoken");
    expect(hasValidTokenV2("a=1; token_v2=mytoken")).toBe(true);
    expect(hasValidTokenV2("a=1; b=2")).toBe(false);
  });
});

describe("buildMigrationEndpoint", () => {
  it("uses migrate for all/none selections", () => {
    expect(
      buildMigrationEndpoint({ subreddits: "all", posts: "none", comments: "none", multireddits: "none" })
    ).toBe("/api/migrate");
  });

  it("uses migrate-custom when any custom selection", () => {
    expect(
      buildMigrationEndpoint({ subreddits: "custom", posts: "none", comments: "none", multireddits: "none" })
    ).toBe("/api/migrate-custom");
  });
});

describe("buildMigrationRequest", () => {
  it("builds full migration cookie request", () => {
    const body = buildMigrationRequest({
      authMethod: "cookie",
      sourceToken: "src",
      destToken: "dest",
      selections: { subreddits: "all", posts: "all", comments: "none", multireddits: "none", selectedSubreddits: [], selectedPosts: [], selectedComments: [], selectedMultireddits: [] },
      deleteFlags: { subreddits: false, posts: true, comments: false },
    });
    expect(body.auth_method).toBe("cookie");
    expect(body.preferences.migrate_subreddit_bool).toBe(true);
    expect(body.preferences.delete_post_bool).toBe(true);
  });

  it("builds custom migration request", () => {
    const body = buildMigrationRequest({
      authMethod: "cookie",
      sourceToken: "src",
      destToken: "dest",
      selections: {
        subreddits: "custom",
        posts: "none",
        comments: "none",
        multireddits: "none",
        selectedSubreddits: ["funny"],
        selectedPosts: [],
        selectedComments: [],
        selectedMultireddits: [],
      },
      deleteFlags: { subreddits: false, posts: false, comments: false },
    });
    expect(body.selected_subreddits).toEqual(["funny"]);
    expect(body.preferences).toBeUndefined();
  });
});
