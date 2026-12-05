
| Profil | Metrik | Median (ms) | P95 (ms) |
|---|---|---:|---:|
| kecil | keygen_params | 3.886 | 5.344 |
| kecil | keygen_sk_pk | 2.063 | 2.791 |
| kecil | keygen_rlk | 5.884 | 7.653 |
| kecil | keygen_total | 12.831 | 15.337 |
| kecil | client_encrypt_amount | 3.926 | 4.848 |
| kecil | client_encrypt_metadata | 4.041 | 6.851 |
| kecil | client_decrypt_amount | 4.216 | 6.168 |
| kecil | client_decrypt_metadata | 6.634 | 8.680 |
| kecil | server_parse_ciphertext | 0.619 | 1.078 |
| kecil | server_topup_add | 0.180 | 0.248 |
| kecil | server_encrypt_operands | 3.783 | 4.224 |
| kecil | server_mul | 0.249 | 0.283 |
| kecil | server_relinearize | 4.020 | 5.866 |
| kecil | server_rescale | 0.711 | 1.558 |
| kecil | server_transact_sub | 0.137 | 0.356 |
| kecil | server_bill_evaluate | 8.863 | 10.197 |
| kecil | server_transact_total | 13.980 | 21.314 |
| kecil | server_batch_full | 13.860 | 17.339 |
| kecil | e2e_topup | 34.926 | 66.333 |
| kecil | e2e_transact | 72.871 | 101.269 |
| kecil | e2e_batch_full | 42.644 | 58.891 |
| besar | keygen_params | 4.354 | 6.111 |
| besar | keygen_sk_pk | 4.578 | 7.248 |
| besar | keygen_rlk | 11.460 | 15.372 |
| besar | keygen_total | 20.589 | 22.428 |
| besar | client_encrypt_amount | 8.180 | 10.931 |
| besar | client_encrypt_metadata | 8.369 | 9.160 |
| besar | client_decrypt_amount | 7.834 | 8.884 |
| besar | client_decrypt_metadata | 12.770 | 15.788 |
| besar | server_parse_ciphertext | 1.173 | 1.809 |
| besar | server_topup_add | 0.781 | 0.946 |
| besar | server_encrypt_operands | 7.897 | 8.215 |
| besar | server_mul | 0.496 | 0.632 |
| besar | server_relinearize | 8.894 | 10.735 |
| besar | server_rescale | 1.524 | 2.003 |
| besar | server_transact_sub | 0.247 | 0.312 |
| besar | server_bill_evaluate | 18.593 | 19.942 |
| besar | server_transact_total | 27.980 | 29.193 |
| besar | server_batch_full | 27.624 | 28.717 |
| besar | e2e_topup | 52.975 | 80.530 |
| besar | e2e_transact | 121.912 | 144.986 |
| besar | e2e_batch_full | 78.588 | 91.169 |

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
| kecil | R1 dasar | 5 | 1.808e-05 |
| kecil | R2 nominal desimal | 6 | 3.148e-05 |
| kecil | R3 panjang | 20 | 6.802e-05 |
| kecil | R4 saldo negatif | 4 | 2.995e-05 |
| kecil | R5 kuantitas besar | 5 | 2.511e-04 |
| besar | R1 dasar | 5 | 1.920e-06 |
| besar | R2 nominal desimal | 6 | 2.629e-06 |
| besar | R3 panjang | 20 | 1.017e-05 |
| besar | R4 saldo negatif | 4 | 6.510e-06 |
| besar | R5 kuantitas besar | 5 | 1.970e-04 |
