import {
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  type ErrorComponentProps,
} from "@tanstack/react-router";

import { VersaoDoSistema } from "@/features/sistema";

function Layout() {
  return (
    <main className="flex min-h-svh items-center justify-center p-6">
      <Outlet />
    </main>
  );
}

function ErroDaRota({ reset }: ErrorComponentProps) {
  return (
    <div role="alert" className="space-y-2 text-center">
      <p>Algo deu errado nesta tela.</p>
      <button type="button" className="underline" onClick={reset}>
        Tentar de novo
      </button>
    </div>
  );
}

const raiz = createRootRoute({ component: Layout });

const inicio = createRoute({ getParentRoute: () => raiz, path: "/", component: VersaoDoSistema });

export const router = createRouter({
  routeTree: raiz.addChildren([inicio]),
  defaultErrorComponent: ErroDaRota,
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
