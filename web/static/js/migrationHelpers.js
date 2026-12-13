/**
 * Pure helpers for building migration API requests (testable without DOM).
 */

export function buildMigrationEndpoint(selections) {
  const hasCustom =
    selections.subreddits === "custom" ||
    selections.posts === "custom" ||
    selections.comments === "custom" ||
    selections.multireddits === "custom";
  return hasCustom ? "/api/migrate-custom" : "/api/migrate";
}

export function buildMigrationRequest({
  authMethod,
  sourceToken,
  destToken,
  sourceUsername,
  destUsername,
  selections,
  deleteFlags,
}) {
  const hasCustom =
    selections.subreddits === "custom" ||
    selections.posts === "custom" ||
    selections.comments === "custom" ||
    selections.multireddits === "custom";

  if (hasCustom) {
    const base = {
      selected_subreddits: selections.subreddits === "custom" ? selections.selectedSubreddits : [],
      selected_posts: selections.posts === "custom" ? selections.selectedPosts : [],
      selected_comments: selections.comments === "custom" ? selections.selectedComments : [],
      selected_multireddits: selections.multireddits === "custom" ? selections.selectedMultireddits : [],
      delete_source_subreddits: deleteFlags.subreddits,
      delete_source_posts: deleteFlags.posts,
      delete_source_comments: deleteFlags.comments,
    };
    if (authMethod === "oauth") {
      return {
        auth_method: "oauth",
        source_account_token: sourceToken,
        dest_account_token: destToken,
        source_account_username: sourceUsername,
        dest_account_username: destUsername,
        ...base,
      };
    }
    return {
      auth_method: "cookie",
      source_account_cookie: sourceToken,
      dest_account_cookie: destToken,
      ...base,
    };
  }

  const preferences = {
    migrate_subreddit_bool: selections.subreddits === "all",
    migrate_post_bool: selections.posts === "all",
    migrate_comment_bool: selections.comments === "all",
    migrate_multireddit_bool: selections.multireddits === "all",
    delete_post_bool: deleteFlags.posts,
    delete_comment_bool: deleteFlags.comments,
    delete_subreddit_bool: deleteFlags.subreddits,
  };

  if (authMethod === "oauth") {
    return {
      auth_method: "oauth",
      source_account_token: sourceToken,
      dest_account_token: destToken,
      source_account_username: sourceUsername,
      dest_account_username: destUsername,
      preferences,
    };
  }
  return {
    auth_method: "cookie",
    source_account_cookie: sourceToken,
    dest_account_cookie: destToken,
    preferences,
  };
}

export function buildAuthRequestBody(authMethod, cookieToken, accessToken, username) {
  if (authMethod === "oauth") {
    return {
      auth_method: "oauth",
      access_token: accessToken,
      username,
    };
  }
  return {
    auth_method: "cookie",
    cookie: cookieToken,
  };
}

export function isAccountVerified(authMethod, cookieVerified, oauthVerified) {
  if (authMethod === "cookie") return cookieVerified;
  if (authMethod === "oauth") return oauthVerified;
  return false;
}

export function getCookieObject(cookie) {
  const cookieData = {};
  if (!cookie) return cookieData;
  cookie.split(";").forEach((item) => {
    const parts = item.trim().split("=");
    if (parts.length >= 2) {
      cookieData[parts[0]] = parts.slice(1).join("=");
    }
  });
  return cookieData;
}

export function hasValidTokenV2(cookie) {
  const data = getCookieObject(cookie);
  return data.token_v2 !== undefined && data.token_v2 !== "";
}
