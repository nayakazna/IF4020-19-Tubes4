
| Profil | Metrik | Median (ms) | P95 (ms) |
|---|---|---:|---:|
| kecil | keygen_params | 3.828 | 5.094 |
| kecil | keygen_sk_pk | 2.097 | 2.746 |
| kecil | keygen_rlk | 5.826 | 6.788 |
| kecil | keygen_total | 12.734 | 27.689 |
| kecil | client_encrypt_amount | 9.768 | 12.112 |
| kecil | client_encrypt_metadata | 9.574 | 12.979 |
| kecil | client_decrypt_amount | 8.795 | 9.889 |
| kecil | client_decrypt_metadata | 15.242 | 17.136 |
| kecil | server_parse_ciphertext | 1.649 | 2.527 |
| kecil | server_topup_add | 0.406 | 0.465 |
| kecil | server_encrypt_operands | 9.187 | 10.977 |
| kecil | server_mul | 0.614 | 0.775 |
| kecil | server_relinearize | 9.332 | 11.152 |
| kecil | server_rescale | 1.641 | 2.668 |
| kecil | server_transact_sub | 0.315 | 0.709 |
| kecil | server_bill_evaluate | 20.867 | 23.552 |
| kecil | server_transact_total | 33.050 | 38.220 |
| kecil | server_batch_full | 31.925 | 36.034 |
| kecil | e2e_topup | 83.040 | 213.276 |
| kecil | e2e_transact | 165.103 | 187.738 |
| kecil | e2e_batch_full | 105.834 | 127.872 |
| kecil | server_batch_2 | 34.252 | 38.204 |
| kecil | server_single_2 | 70.808 | 78.418 |
| kecil | e2e_batch_2 | 103.568 | 122.547 |
| kecil | e2e_single_2 | 344.840 | 393.868 |
| kecil | server_batch_8 | 38.088 | 50.736 |
| kecil | server_single_8 | 281.906 | 324.547 |
| kecil | e2e_batch_8 | 104.523 | 128.649 |
| kecil | e2e_single_8 | 895.819 | 1050.514 |
| besar | keygen_params | 5.455 | 6.714 |
| besar | keygen_sk_pk | 4.741 | 11.231 |
| besar | keygen_rlk | 13.478 | 29.303 |
| besar | keygen_total | 23.588 | 48.222 |
| besar | client_encrypt_amount | 14.960 | 25.685 |
| besar | client_encrypt_metadata | 8.719 | 12.097 |
| besar | client_decrypt_amount | 8.153 | 9.094 |
| besar | client_decrypt_metadata | 14.794 | 24.285 |
| besar | server_parse_ciphertext | 1.184 | 2.062 |
| besar | server_topup_add | 0.306 | 0.517 |
| besar | server_encrypt_operands | 8.104 | 11.669 |
| besar | server_mul | 0.519 | 0.940 |
| besar | server_relinearize | 8.722 | 9.562 |
| besar | server_rescale | 1.495 | 1.976 |
| besar | server_transact_sub | 0.256 | 0.450 |
| besar | server_bill_evaluate | 18.682 | 24.113 |
| besar | server_transact_total | 30.678 | 45.335 |
| besar | server_batch_full | 28.854 | 34.841 |
| besar | e2e_topup | 62.223 | 87.712 |
| besar | e2e_transact | 149.567 | 193.672 |
| besar | e2e_batch_full | 91.269 | 119.348 |
| besar | server_batch_2 | 31.301 | 39.182 |
| besar | server_single_2 | 66.876 | 90.659 |
| besar | e2e_batch_2 | 78.833 | 95.540 |
| besar | e2e_single_2 | 310.399 | 410.352 |
| besar | server_batch_8 | 40.277 | 48.349 |
| besar | server_single_8 | 248.373 | 325.950 |
| besar | e2e_batch_8 | 88.388 | 151.745 |
| besar | e2e_single_8 | 1662.946 | 1887.880 |

| Profil | Artefak | Biner (KiB) | Base64 (KiB) |
|---|---|---:|---:|
| kecil | parameter | 0.25 | 0.34 |
| kecil | secret_key | 320.05 | 426.74 |
| kecil | public_key | 640.12 | 853.49 |
| kecil | relin_key | 2560.52 | 3414.02 |
| kecil | ciphertext_saldo_awal (level L) | 512.36 | 683.14 |
| kecil | ciphertext_nominal_topup (level L) | 512.36 | 683.14 |
| kecil | ciphertext_kuantitas (level L) | 512.36 | 683.14 |
| kecil | ciphertext_metadata (level L) | 512.36 | 683.14 |
| kecil | ciphertext_tagihan (level 1) | 256.33 | 341.77 |
| kecil | ciphertext_saldo_setelah_transaksi (level 1) | 256.33 | 341.77 |
| kecil | berkas_ekspor_kunci (JSON) | 4694.67 | 4694.67 |
| besar | parameter | 0.27 | 0.36 |
| besar | secret_key | 640.05 | 853.41 |
| besar | public_key | 1280.12 | 1706.82 |
| besar | relin_key | 5120.52 | 6827.36 |
| besar | ciphertext_saldo_awal (level L) | 1024.36 | 1365.81 |
| besar | ciphertext_nominal_topup (level L) | 1024.36 | 1365.81 |
| besar | ciphertext_kuantitas (level L) | 1024.36 | 1365.81 |
| besar | ciphertext_metadata (level L) | 1024.36 | 1365.81 |
| besar | ciphertext_tagihan (level 1) | 512.33 | 683.10 |
| besar | ciphertext_saldo_setelah_transaksi (level 1) | 512.33 | 683.10 |
| besar | berkas_ekspor_kunci (JSON) | 9388.02 | 9388.02 |

| Profil | Rangkaian | Operasi | Galat absolut terbesar |
|---|---|---:|---:|
| kecil | R1 dasar | 5 | 3.424e-05 |
| kecil | R2 nominal desimal | 6 | 3.798e-05 |
| kecil | R3 panjang | 20 | 1.234e-04 |
| kecil | R4 saldo negatif | 4 | 2.010e-05 |
| kecil | R5 kuantitas besar | 5 | 5.493e-04 |
| besar | R1 dasar | 5 | 1.420e-06 |
| besar | R2 nominal desimal | 6 | 5.285e-06 |
| besar | R3 panjang | 20 | 4.679e-06 |
| besar | R4 saldo negatif | 4 | 1.971e-06 |
| besar | R5 kuantitas besar | 5 | 9.554e-05 |
