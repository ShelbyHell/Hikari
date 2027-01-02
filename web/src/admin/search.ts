// What each page keeps in its URL. Kept apart from the pages: the router checks the search
// of a route before its (lazy) page is loaded, so these must not pull the pages into the
// first chunk.
import type { User } from "../api/client";

type CreateSearch = { create?: true };

export function validateCreate(s: Record<string, unknown>): CreateSearch {
  return { create: s.create === true || s.create === "true" ? true : undefined };
}

/** Keep the current tab and scroll position when toggling a creation form. */
export function createDrawer(open: boolean) {
  return {
    search: <S extends CreateSearch>(s: S) => ({ ...s, create: open ? true as const : undefined }),
    replace: true,
    resetScroll: false,
  };
}

export const USER_STATES = ["all", "active", "expiring", "limited", "expired", "disabled"] as const;
export const USER_SOURCES = ["all", "admin", "bot", "trial", "free", "import"] as const;
/** Hidden users: left off the list, listed with the rest, or the only ones listed. */
export const USER_HIDDEN = ["hide", "show", "only"] as const;
/**
 * The filters of the users list live in the URL, so a reload or a shared link keeps them.
 * What is the default (any folder, any source, hidden left off) is left out of it.
 * folder: "none" (outside folders) or a folder's id.
 */
export type UsersSearch = CreateSearch & {
  state: "all" | User["state"];
  q: string;
  user?: number;
  folder?: number | "none";
  source?: Exclude<(typeof USER_SOURCES)[number], "all">;
  hidden?: Exclude<(typeof USER_HIDDEN)[number], "hide">;
};

export const SETTINGS_TABS = ["general", "subscription", "page", "routing", "security", "system", "import"] as const;
/** The parts of the sections that have them: the subscription page's editor and the routing. */
export const SETTINGS_PARTS = {
  page: ["look", "brand", "blocks", "apps", "docs", "css"],
} as const;
export type SettingsSearch = { tab: (typeof SETTINGS_TABS)[number]; part?: string };

export const TARIFF_TABS = ["tariffs", "pools", "packages"] as const;
export type TariffsSearch = CreateSearch & { tab: (typeof TARIFF_TABS)[number] };

/** Payments open on their history; without a way to take payments yet, on setting one up. */
export const PAYMENT_TABS = ["history", "methods", "rules", "promocodes"] as const;
export type PaymentsSearch = { tab?: (typeof PAYMENT_TABS)[number]; promo?: (typeof PROMO_TABS)[number] };

export const PROMO_TABS = ["codes", "history"] as const;

export const TELEGRAM_TABS = ["connect", "menu", "notify", "infra", "broadcast"] as const;
export type TelegramSearch = { tab: (typeof TELEGRAM_TABS)[number] };

/** The addons open on what is installed; the catalog keeps its search and its filter by kind. */
export const ADDON_TABS = ["installed", "catalog"] as const;
export const ADDON_KINDS = ["bot", "payment", "ui"] as const;
export type AddonKind = (typeof ADDON_KINDS)[number];
export type AddonsSearch = { tab?: (typeof ADDON_TABS)[number]; q?: string; kind?: AddonKind };
