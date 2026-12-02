// Cetak satu elemen halaman lewat dialog cetak browser (surat MCU 2-5, dokumen offer 2-6). Elemen diberi class
// "printable" + atribut data-print-id; CSS @media print di index.css menyembunyikan sisa halaman.
export function printElement(id: string) {
  const el = document.querySelector(`[data-print-id="${CSS.escape(id)}"]`);
  if (!el) return;
  el.classList.add("print-target");
  document.body.dataset.printing = "1";
  const done = () => {
    delete document.body.dataset.printing;
    el.classList.remove("print-target");
    window.removeEventListener("afterprint", done);
  };
  window.addEventListener("afterprint", done);
  window.print();
}
