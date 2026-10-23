import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "./estilos.css";
import { router } from "./router";

const queryClient = new QueryClient();

const elemento = document.getElementById("raiz");
if (elemento === null) {
  throw new Error("index.html sem o elemento #raiz");
}

createRoot(elemento).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
);
