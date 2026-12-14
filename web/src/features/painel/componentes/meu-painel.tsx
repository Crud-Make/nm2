import { PainelEmpresarial } from "./painel-empresarial";
import { PainelJuridico } from "./painel-juridico";
import { SlotsProvider, type SlotsDoPainel } from "./slots";

export function MeuPainel({
  ambiente,
  admin,
  slots = {},
}: {
  ambiente: "juridico" | "empresarial";
  admin: boolean;
  slots?: SlotsDoPainel;
}) {
  return (
    <SlotsProvider slots={slots}>
      {ambiente === "empresarial" ? (
        <PainelEmpresarial admin={admin} />
      ) : (
        <PainelJuridico admin={admin} />
      )}
    </SlotsProvider>
  );
}
