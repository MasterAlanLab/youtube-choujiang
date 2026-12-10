import { createRouter, type RouteDefinition } from "@solidjs/router";
import { lazy } from "solid-js";
import locales from "./i18n/locales";

const Home = lazy(() => import("./pages/public"), { export: "Home" });
const Detail = lazy(() => import("./pages/public"), { export: "Detail" });
const Winners = lazy(() => import("./pages/public"), { export: "Winners" });
const NotFound = lazy(() => import("./pages/public"), { export: "NotFound" });
const Login = lazy(() => import("./pages/admin"), { export: "Login" });
const LegalPage = lazy(() => import("./pages/legal"), { export: "LegalPage" });
const AdminLayout = lazy(() => import("./pages/admin"), {
  export: "AdminLayout",
});
const Dashboard = lazy(() => import("./pages/admin"), { export: "Dashboard" });
const AdminEvents = lazy(() => import("./pages/admin"), {
  export: "AdminEvents",
});
const AdminSettings = lazy(() => import("./pages/admin"), {
  export: "AdminSettings",
});
const ActivityLog = lazy(() => import("./pages/admin"), {
  export: "ActivityLog",
});
const EventEditor = lazy(() => import("./pages/admin-events"), {
  export: "EventEditor",
});
const WinnerPage = lazy(() => import("./pages/admin-winners"), {
  export: "WinnerPage",
});

function localized(prefix: string): RouteDefinition[] {
  return [
    { path: prefix || "/", component: Home },
    { path: prefix + "/giveaways", component: Home },
    { path: prefix + "/giveaways/:slug", component: Detail },
    { path: prefix + "/winners", component: Winners },
    {
      path: prefix + "/legal/privacy-policy",
      component: () => <LegalPage kind="privacy" />,
    },
    {
      path: prefix + "/legal/terms",
      component: () => <LegalPage kind="terms" />,
    },
    {
      path: prefix + "/legal/cookies",
      component: () => <LegalPage kind="cookies" />,
    },
    { path: prefix + "/admin/login", component: Login },
    {
      path: prefix + "/admin",
      component: AdminLayout,
      children: [
        { path: "/", component: Dashboard },
        { path: "/events", component: AdminEvents },
        { path: "/events/new", component: EventEditor },
        { path: "/events/:id", component: EventEditor },
        { path: "/winners", component: WinnerPage },
        { path: "/audit", component: ActivityLog },
        { path: "/settings", component: AdminSettings },
      ],
    },
  ];
}
export const Router = createRouter({
  routes: [
    ...Object.values(locales).flatMap(localized),
    { path: "/*rest", component: NotFound },
  ],
});
