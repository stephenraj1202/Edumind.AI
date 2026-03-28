"""Download all TN 12th std books (new edition) from Google Drive."""
import os, time, gdown

OUT = r"D:\MyWorkSpace\EduMind.AI\books"
os.makedirs(OUT, exist_ok=True)

BOOKS = [
    # ── Tamil Medium (TM) ─────────────────────────────────────────────────────
    ("std12_termAll_TM_accountancy.pdf",            "https://drive.google.com/file/d/141fKnksSn5MXhRR365QVrtTYbIHjYUbS/view"),
    ("std12_termAll_TM_advance_tamil.pdf",          "https://drive.google.com/file/d/1Txs5lk7PAoJA2YQO9ksgHQcmdCNGM9vh/view"),
    ("std12_termAll_TM_agricultural_science.pdf",   "https://drive.google.com/file/d/1A33PP5riBa1Evju9cAfdCx4PM5YV7sBr/view"),
    ("std12_termAll_TM_auditing.pdf",               "https://drive.google.com/file/d/17PJS8K8IJnzzzMLzsQ15kVHB3GcBJZSP/view"),
    ("std12_termAll_TM_basic_automobile.pdf",       "https://drive.google.com/file/d/130X_1FAywhOCchQXAzD0ki_d3ivxBb-c/view"),
    ("std12_termAll_TM_basic_civil.pdf",            "https://drive.google.com/file/d/1D6kogT46yEGwpN7q6dPwibp5GNVnk4Xa/view"),
    ("std12_termAll_TM_basic_electrical.pdf",       "https://drive.google.com/file/d/1-FIn4TdlnXcK3Vc3fwrWg7QSbTd3QH5_/view"),
    ("std12_termAll_TM_basic_electronics.pdf",      "https://drive.google.com/file/d/1FaGtLeNlEbgTXC19hGSAcIeQZ2EW9Mtp/view"),
    ("std12_termAll_TM_basic_mechanical.pdf",       "https://drive.google.com/file/d/1c6SJcQ-gdgPQK_x98GYgwZJ8zAkoEqSo/view"),
    ("std12_termAll_TM_bio_botany.pdf",             "https://drive.google.com/file/d/1pfq2aInRk1E-CFjabwCb3APV0wNEfs2x/view"),
    ("std12_termAll_TM_bio_chemistry.pdf",          "https://drive.google.com/file/d/1aI5V7qhby5_w1jpGYtmsM4gS0Es1om91/view"),
    ("std12_termAll_TM_bio_zoology.pdf",            "https://drive.google.com/file/d/1WxpPH-nh3Lp1fyY19bQNaS9H2B1rzv4P/view"),
    ("std12_termAll_TM_botany.pdf",                 "https://drive.google.com/file/d/1K7bJ4ugqYfnj-yj-rY3KwNZnNM94hPYg/view"),
    ("std12_termAll_TM_business_maths.pdf",         "https://drive.google.com/file/d/1KZU5YD3oclJKrwE6mS-aEBIIto6nc4Yz/view"),
    ("std12_termAll_TM_chemistry_vol1.pdf",         "https://drive.google.com/file/d/1rTqMSG006EbBr3VJS70Cdkc9HOq2Emk_/view"),
    ("std12_termAll_TM_chemistry_vol2.pdf",         "https://drive.google.com/file/d/1JF-l39S7d9zsml5n32oGmGFku2Id4MbR/view"),
    ("std12_termAll_TM_commerce.pdf",               "https://drive.google.com/file/d/1gYHsYiAlJwad8sZt6rhK-_K0Q3msN2hQ/view"),
    ("std12_termAll_TM_communicative_english.pdf",  "https://drive.google.com/file/d/16Z336erK2EFOq5u3spKsk-oRkXE6Vejs/view"),
    ("std12_termAll_TM_computer_applications.pdf",  "https://drive.google.com/file/d/1kGcURUrshkTWOFsbvpJ-0A4jf2Xv9FZz/view"),
    ("std12_termAll_TM_computer_science.pdf",       "https://drive.google.com/file/d/1fomidm-ZE996YCP18ZENp1bsO-hkibjh/view"),
    ("std12_termAll_TM_economics.pdf",              "https://drive.google.com/file/d/19_O1kokpJiN_7CdPlA2wddNTe1Gs3kPc/view"),
    ("std12_termAll_TM_employability_skills.pdf",   "https://drive.google.com/file/d/18y4ey3-w7Lp8rAaMyS4ieppaQEfyKcHN/view"),
    ("std12_termAll_TM_english.pdf",                "https://drive.google.com/file/d/1AGMM_G3KdHQHyrOkoDm3WtWvNzdalTy-/view"),
    ("std12_termAll_TM_food_service.pdf",           "https://drive.google.com/file/d/1rEJp20If0w7X7NxWVQ0DBSwuGsbPU3IL/view"),
    ("std12_termAll_TM_general_nursing.pdf",        "https://drive.google.com/file/d/1m1vGfLkHGhPV7TukRP01Uli1yf_wELQg/view"),
    ("std12_termAll_TM_geography.pdf",              "https://drive.google.com/file/d/1JvmY3Q6aIK29Tz11Ci5iwyk72k39hY6-/view"),
    ("std12_termAll_TM_history.pdf",                "https://drive.google.com/file/d/1xTzHWDRSt-yrBI1OWXXfSpb7mMFhC1vj/view"),
    ("std12_termAll_TM_home_science.pdf",           "https://drive.google.com/file/d/1xK6zD147QRsF5CW2VZOJS5TIJo1oIS2x/view"),
    ("std12_termAll_TM_maths_vol1.pdf",             "https://drive.google.com/file/d/1fzvsKbCtL8QoqXO7bO-VzcPEez5L4Q2c/view"),
    ("std12_termAll_TM_maths_vol2.pdf",             "https://drive.google.com/file/d/1XdaQTr6BsERWUJNQr-yUsxr7bKnfMxtw/view"),
    ("std12_termAll_TM_micro_biology.pdf",          "https://drive.google.com/file/d/1hB9q5VG9WDGz9dHLohakwHbr8u7jP5YF/view"),
    ("std12_termAll_TM_nutrition.pdf",              "https://drive.google.com/file/d/1EAuhYrJSSKMHJKr5OxcKHJJeoRBe8j5e/view"),
    ("std12_termAll_TM_office_management.pdf",      "https://drive.google.com/file/d/1bAs4BxSz7IyU7ZRVWmNNdhcWz2xdH-oJ/view"),
    ("std12_termAll_TM_physical_education.pdf",     "https://drive.google.com/file/d/1uNDE0HIiaVvmhtPPfIKNp-U6eL9Ah9In/view"),
    ("std12_termAll_TM_physics_vol1.pdf",           "https://drive.google.com/file/d/14FUtTFH7mSh2JXLzITGD5B2ZQ_AV0JpN/view"),
    ("std12_termAll_TM_physics_vol2.pdf",           "https://drive.google.com/file/d/1NLTmtWajs8ddggYND5vOwPdNvp2ENbj7/view"),
    ("std12_termAll_TM_political_science.pdf",      "https://drive.google.com/file/d/18Gdrs13T8ZsWiGB2GA8y7EqG-0mGrj4X/view"),
    ("std12_termAll_TM_statistics.pdf",             "https://drive.google.com/file/d/1zizunTacoY2_tS0ZDQr6GEoKF-tydVB6/view"),
    ("std12_termAll_TM_tamil.pdf",                  "https://drive.google.com/file/d/1hOWONobVmT-F5GCLiv4dRC41SY-CIs1P/view"),
    ("std12_termAll_TM_textiles_technology.pdf",    "https://drive.google.com/file/d/1A0J0g_9O0TcilLnr2OI09HErxciRbSni/view"),
    ("std12_termAll_TM_textiles_dress.pdf",         "https://drive.google.com/file/d/1ugWs5kvAPRYM_OEStR31vg1un1c1naYH/view"),
    ("std12_termAll_TM_zoology.pdf",                "https://drive.google.com/file/d/1wqwHobasDzct80YtalPH_ME3DIOesfgz/view"),

    # ── English Medium (EM) ───────────────────────────────────────────────────
    ("std12_termAll_EM_accountancy.pdf",            "https://drive.google.com/file/d/1eLhaQRA6fbVbWw95V2_wKcwpXNYeZtPE/view"),
    ("std12_termAll_EM_advance_tamil.pdf",          "https://drive.google.com/file/d/1Txs5lk7PAoJA2YQO9ksgHQcmdCNGM9vh/view"),
    ("std12_termAll_EM_auditing.pdf",               "https://drive.google.com/file/d/1F5pJqyz4HuBLfgkuSPH89kBGqNJYUoPS/view"),
    ("std12_termAll_EM_basic_automobile.pdf",       "https://drive.google.com/file/d/1EPvOXVyRst3hfixkDmWuQeKRdT0dTQrh/view"),
    ("std12_termAll_EM_basic_civil.pdf",            "https://drive.google.com/file/d/1Qf5yueEK6rjY267GNv-TuQXhlx6wyDgT/view"),
    ("std12_termAll_EM_basic_electrical.pdf",       "https://drive.google.com/file/d/125v64f5RonWVPR6D5U1dYJf3DIAkiWZo/view"),
    ("std12_termAll_EM_basic_electronics.pdf",      "https://drive.google.com/file/d/1iMsmL8M6hfbPDyBfWN7X1SJeABEfRxpW/view"),
    ("std12_termAll_EM_basic_mechanical.pdf",       "https://drive.google.com/file/d/1VrD9F9prnAABSPT72hTI25buYtCEqGyf/view"),
    ("std12_termAll_EM_bio_botany.pdf",             "https://drive.google.com/file/d/1XYCv-aPGvX5oRwZtRLcXq9T4YSAUC8DP/view"),
    ("std12_termAll_EM_bio_chemistry.pdf",          "https://drive.google.com/file/d/1mwlk7L7fgsFpblAfmUj_L8ET4fwddywg/view"),
    ("std12_termAll_EM_bio_zoology.pdf",            "https://drive.google.com/file/d/14RU-BpdOeFzXz_5EEoG_od36_6NSB2BO/view"),
    ("std12_termAll_EM_botany.pdf",                 "https://drive.google.com/file/d/1lx3v56AdZ4heCqNLTiwuZJgTCfNWtaJT/view"),
    ("std12_termAll_EM_business_maths.pdf",         "https://drive.google.com/file/d/1YiteFy4mldubJKWjUKtcf1kRYlN4jyyT/view"),
    ("std12_termAll_EM_chemistry_vol1.pdf",         "https://drive.google.com/file/d/1KWtBVDVWbnYk3DQN4iDXmz0A7vulrVm0/view"),
    ("std12_termAll_EM_chemistry_vol2.pdf",         "https://drive.google.com/file/d/1xgADsJ_eEO70BYhE2UHtLtYlL1H18Mfv/view"),
    ("std12_termAll_EM_commerce.pdf",               "https://drive.google.com/file/d/132xHRYGirXtqGJDUmZ1ACW8SZPeie4PD/view"),
    ("std12_termAll_EM_communicative_english.pdf",  "https://drive.google.com/file/d/16Z336erK2EFOq5u3spKsk-oRkXE6Vejs/view"),
    ("std12_termAll_EM_computer_applications.pdf",  "https://drive.google.com/file/d/1kbU2Uxg6gtSh_OzH8SZ_ObEWTxkDrahk/view"),
    ("std12_termAll_EM_computer_science.pdf",       "https://drive.google.com/file/d/1MVd5CiTqlkf47d5MVJlCuYHzuvvyzaps/view"),
    ("std12_termAll_EM_computer_technology.pdf",    "https://drive.google.com/file/d/1hzVCmQkICe0U9TNu0M-OSygDtyOG7a8E/view"),
    ("std12_termAll_EM_economics.pdf",              "https://drive.google.com/file/d/1d1qixVtbC6Jk1cAjN89RqM-CEq58KF9P/view"),
    ("std12_termAll_EM_employability_skills.pdf",   "https://drive.google.com/file/d/1cF_Jrbm19IoD9IjeIx0Dms33-1W1njgm/view"),
    ("std12_termAll_EM_english.pdf",                "https://drive.google.com/file/d/1AGMM_G3KdHQHyrOkoDm3WtWvNzdalTy-/view"),
    ("std12_termAll_EM_food_service.pdf",           "https://drive.google.com/file/d/1D1FQeR2SZVzskVZ-Y9Lu36hrgoF0ILMt/view"),
    ("std12_termAll_EM_general_nursing.pdf",        "https://drive.google.com/file/d/1kHRCeDCZSCQggtQ3EuadakKkLb8nMvfO/view"),
    ("std12_termAll_EM_geography.pdf",              "https://drive.google.com/file/d/1qzoYKOvJUflR0vmeyaCAuHF1SAkI9M_k/view"),
    ("std12_termAll_EM_history.pdf",                "https://drive.google.com/file/d/1g2bTvJ7iDUbr8BbfPLEOI-0bismofCFH/view"),
    ("std12_termAll_EM_home_science.pdf",           "https://drive.google.com/file/d/1FKmRoxPmzKwsKPIYqZyDFZh94OUsMTKN/view"),
    ("std12_termAll_EM_maths_vol1.pdf",             "https://drive.google.com/file/d/1_auJ33Wb1pI2_DxahdqJ1poiRUh6hqvm/view"),
    ("std12_termAll_EM_maths_vol2.pdf",             "https://drive.google.com/file/d/1EpNZmRikhWY6zsYRMnAtC4N_K6S3iB34/view"),
    ("std12_termAll_EM_micro_biology.pdf",          "https://drive.google.com/file/d/1PgSOCuZZcvlSuyWiN02IRRJGXnJgJJ7-/view"),
    ("std12_termAll_EM_nutrition.pdf",              "https://drive.google.com/file/d/17594-naLW9JSeuWhel8a9PuzXE1IbWcf/view"),
    ("std12_termAll_EM_office_management.pdf",      "https://drive.google.com/file/d/1SNHZEPM3w4aJCSKm4YyWcIacq00xLUy0/view"),
    ("std12_termAll_EM_physical_education.pdf",     "https://drive.google.com/file/d/1b4vfyQ27-Xoaolyb4mNWEBdxG9yu_IaF/view"),
    ("std12_termAll_EM_physics_vol1.pdf",           "https://drive.google.com/file/d/1fCGFMpgWHYwnDwj1C2q7ZnKzSvuJnTpC/view"),
    ("std12_termAll_EM_physics_vol2.pdf",           "https://drive.google.com/file/d/1Wym407rJT8FWOOwnwGEOLVrA0VDJmQYv/view"),
    ("std12_termAll_EM_political_science.pdf",      "https://drive.google.com/file/d/1EA6HkTicMU9aHmqOlS1gcI4Y8V0I-TT5/view"),
    ("std12_termAll_EM_statistics.pdf",             "https://drive.google.com/file/d/1TAggkf6z0l1lvJ6RskYD7WBXeDqQ7ksE/view"),
    ("std12_termAll_EM_tamil.pdf",                  "https://drive.google.com/file/d/1hOWONobVmT-F5GCLiv4dRC41SY-CIs1P/view"),
    ("std12_termAll_EM_textiles_dress.pdf",         "https://drive.google.com/file/d/1iZl1wDPr-oPLOlsF3eeQT4-TzA_UDlk9/view"),
    ("std12_termAll_EM_zoology.pdf",                "https://drive.google.com/file/d/1ZB_QWhgaxbwQAJtduDEou1l-eah7i-uR/view"),
]

ok = skip = fail = 0
failed = []
total = len(BOOKS)

for i, (fname, url) in enumerate(BOOKS, 1):
    dest = os.path.join(OUT, fname)
    if os.path.exists(dest) and os.path.getsize(dest) > 10_000:
        print(f"[{i}/{total}] SKIP: {fname}")
        skip += 1
        continue

    print(f"[{i}/{total}] {fname} ...", end=" ", flush=True)
    downloaded = False
    for attempt in range(3):
        try:
            gdown.download(url, dest, quiet=True, fuzzy=True)
            sz = os.path.getsize(dest) if os.path.exists(dest) else 0
            if sz > 10_000:
                print(f"OK ({sz//1024} KB)")
                ok += 1
                downloaded = True
                break
            else:
                if os.path.exists(dest): os.remove(dest)
                wait = 15 * (attempt + 1)
                print(f"small wait {wait}s...", end=" ", flush=True)
                time.sleep(wait)
        except Exception as e:
            wait = 15 * (attempt + 1)
            print(f"err wait {wait}s...", end=" ", flush=True)
            time.sleep(wait)

    if not downloaded:
        print("FAILED")
        fail += 1
        failed.append(fname)

    time.sleep(8)

print(f"\n{'='*55}")
print(f"Done. OK={ok}  Skipped={skip}  Failed={fail}")
if failed:
    print("Failed:")
    for f in failed: print(f"  {f}")
total_all = len([f for f in os.listdir(OUT) if f.endswith('.pdf')])
std12 = len([f for f in os.listdir(OUT) if f.startswith('std12')])
print(f"Std12 PDFs: {std12}/{total}  |  Total books: {total_all}")
