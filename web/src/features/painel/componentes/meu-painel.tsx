import { PainelEmpresarial } from "./painel-empresarial";
import { PainelJuridico } from "./painel-juridico";

export function MeuPainel({
  ambiente,
  admin,
}: {
  ambiente: "juridico" | "empresarial";
  admin: boolean;
}) {
  if (ambiente === "empresarial") return <PainelEmpresarial admin={admin} />;
  return <PainelJuridico admin={admin} />;
}
