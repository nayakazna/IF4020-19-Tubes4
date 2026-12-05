| Profil | Metrik | Median (ms) | P95 (ms) |
|---|---|---:|---:|
| kecil | keygen_params | 4.477 | 8.094 |
| kecil | keygen_sk_pk | 2.095 | 2.565 |
| kecil | keygen_rlk | 5.811 | 7.424 |
| kecil | keygen_total | 12.686 | 39.156 |
| kecil | client_encrypt_amount | 9.602 | 14.347 |
| kecil | client_encrypt_metadata | 9.270 | 10.345 |
| kecil | client_decrypt_amount | 8.935 | 12.464 |
| kecil | client_decrypt_metadata | 18.264 | 23.695 |
| kecil | server_parse_ciphertext | 1.634 | 2.417 |
| kecil | server_topup_add | 0.379 | 0.394 |
| kecil | server_encrypt_operands | 9.505 | 15.023 |
| kecil | server_mul | 0.733 | 1.047 |
| kecil | server_relinearize | 9.086 | 11.074 |
| kecil | server_rescale | 1.565 | 2.152 |
| kecil | server_transact_sub | 0.324 | 0.430 |
| kecil | server_bill_evaluate | 21.907 | 28.002 |
| kecil | server_transact_total | 34.458 | 46.277 |
| kecil | server_batch_full | 33.327 | 49.792 |
| kecil | e2e_topup | 80.035 | 111.467 |
| kecil | e2e_transact | 185.280 | 252.533 |
| kecil | e2e_batch_full | 97.117 | 127.486 |
| kecil | server_batch_2 | 36.015 | 44.563 |
| kecil | server_single_2 | 91.121 | 107.622 |
| kecil | e2e_batch_2 | 128.071 | 152.679 |
| kecil | e2e_single_2 | 420.769 | 474.077 |
| kecil | server_batch_8 | 32.463 | 40.462 |
| kecil | server_single_8 | 350.831 | 376.281 |
| kecil | e2e_batch_8 | 130.269 | 160.405 |
| kecil | e2e_single_8 | 2174.377 | 2352.969 |
| besar | keygen_params | 11.478 | 16.294 |
| besar | keygen_sk_pk | 11.238 | 15.695 |
| besar | keygen_rlk | 33.645 | 41.673 |
| besar | keygen_total | 64.955 | 77.813 |
| besar | client_encrypt_amount | 28.354 | 35.883 |
| besar | client_encrypt_metadata | 26.688 | 34.594 |
| besar | client_decrypt_amount | 23.386 | 28.252 |
| besar | client_decrypt_metadata | 37.809 | 44.364 |
| besar | server_parse_ciphertext | 4.461 | 14.829 |
| besar | server_topup_add | 0.863 | 1.225 |
| besar | server_encrypt_operands | 20.770 | 22.967 |
| besar | server_mul | 1.225 | 2.187 |
| besar | server_relinearize | 20.239 | 24.368 |
| besar | server_rescale | 4.169 | 6.856 |
| besar | server_transact_sub | 0.694 | 1.403 |
| besar | server_bill_evaluate | 53.303 | 70.872 |
| besar | server_transact_total | 86.942 | 99.325 |
| besar | server_batch_full | 87.713 | 102.086 |
| besar | e2e_topup | 154.796 | 182.260 |
| besar | e2e_transact | 352.774 | 393.498 |
| besar | e2e_batch_full | 231.655 | 268.300 |
| besar | server_batch_2 | 85.500 | 101.612 |
| besar | server_single_2 | 155.330 | 181.485 |
| besar | e2e_batch_2 | 208.394 | 245.673 |
| besar | e2e_single_2 | 775.412 | 893.829 |
| besar | server_batch_8 | 88.577 | 101.828 |
| besar | server_single_8 | 696.719 | 738.693 |
| besar | e2e_batch_8 | 240.415 | 272.852 |
| besar | e2e_single_8 | 3962.615 | 4203.873 |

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
| kecil | R1 dasar | 5 | 3.755e-05 |
| kecil | R2 nominal desimal | 6 | 9.193e-05 |
| kecil | R3 panjang | 20 | 8.096e-05 |
| kecil | R4 saldo negatif | 4 | 1.547e-04 |
| kecil | R5 kuantitas besar | 5 | 1.027e-03 |
| besar | R1 dasar | 5 | 1.420e-06 |
| besar | R2 nominal desimal | 6 | 2.320e-06 |
| besar | R3 panjang | 20 | 1.416e-05 |
| besar | R4 saldo negatif | 4 | 1.120e-05 |
| besar | R5 kuantitas besar | 5 | 2.042e-04 |
