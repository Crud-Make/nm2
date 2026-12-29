import { useNavigate } from "@tanstack/react-router";

import { TelaDeLogin } from "@/features/login";

import { VOLTA } from "./volta-do-login";

export function RotaLogin() {
  const navegar = useNavigate();
  // quem abriu o app do celular (/treinar) volta para ele depois de entrar
  const aoEntrar = () => {
    const app = sessionStorage.getItem(VOLTA) === "/treinar";
    sessionStorage.removeItem(VOLTA);
    void navegar(app ? { to: "/treinar" } : { to: "/caixa", search: { aba: "fila" } });
  };
  return <TelaDeLogin aoEntrar={aoEntrar} />;
}
