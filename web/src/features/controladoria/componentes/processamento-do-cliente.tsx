import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import { Button } from "@/ui/button";

import type { Pasta } from "../api/pasta";

// trava de processamento: travado, os arquivos ficam guardados mas não são vinculados nem lidos pelo Caco
function useAlterarProcessamento(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (autorizado: boolean) =>
      exigir(
        await cliente.PUT("/v1/clientes/{id}/processamento", {
          params: { path: { id } },
          body: { autorizado },
        }),
        "alterar processamento",
      ),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: ["controladoria", "pasta", id],
      });
      void queryClient.invalidateQueries({
        queryKey: ["controladoria", "atividade", id],
      });
    },
  });
}

export function ProcessamentoDoCliente({
  pasta,
  gestor,
}: {
  pasta: Pasta;
  gestor: boolean;
}) {
  const alterar = useAlterarProcessamento(pasta.id);
  const autorizado = pasta.processamentoAutorizado !== false;
  return (
    <div className="mb-3 flex flex-wrap items-center gap-2 text-sm">
      <span
        className={`rounded-full px-2 py-0.5 text-xs font-medium ${
          autorizado
            ? "bg-emerald-100 text-emerald-800"
            : "bg-amber-100 text-amber-900"
        }`}
      >
        {autorizado ? "Processamento autorizado" : "Processamento travado"}
      </span>
      {!autorizado && (
        <span className="text-muted-foreground">
          Os arquivos ficam guardados aguardando autorização.
        </span>
      )}
      {gestor && (
        <Button
          variante="contorno"
          className="h-7 px-2 text-xs"
          disabled={alterar.isPending}
          onClick={() => alterar.mutate(!autorizado)}
        >
          {autorizado ? "Travar processamento" : "Autorizar processamento"}
        </Button>
      )}
      {alterar.isError && (
        <span role="alert" className="text-destructive">
          Não deu certo. Tente de novo.
        </span>
      )}
    </div>
  );
}
