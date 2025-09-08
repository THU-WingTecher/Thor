# Thor LLM-based Oracle Evaluation

This document provides detailed results of the accuracy and robustness evaluation 
for the LLM-based oracle module described in Section 6 of the paper.

## Tested Bugs for FN evaluation (15 cases across 3 platforms)

| Bug ID | Platform   | Description (short)                                          | Detected by Oracle | Bug link                                                     | Notes                                                        |
| ------ | ---------- | ------------------------------------------------------------ | ------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ |
| F1     | FISCO BCOS | transaction hash mismatching                                 | ✅ Yes              | https://github.com/FISCO-BCOS/FISCO-BCOS/issues/4288         | --                                                           |
| F2     | FISCO BCOS | Safety issues where two requests get different results       | ✅ Yes              | https://github.com/FISCO-BCOS/FISCO-BCOS/issues/3629         | --                                                           |
| F3     | FISCO BCOS | consensus failure                                            | ✅ Yes              | https://github.com/FISCO-BCOS/FISCO-BCOS/issues/3600         | --                                                           |
| F4     | FISCO BCOS | Block sync inconsistency                                     | ✅ Yes              | https://github.com/FISCO-BCOS/FISCO-BCOS/issues/2910         | --                                                           |
| F5     | FISCO BCOS | inconsistent blocks in various nodes                         | ✅ Yes              | https://github.com/FISCO-BCOS/FISCO-BCOS/issues/2213         | --                                                           |
| C1     | Chainmaker | re-enter peer does not sync successfully                     | ✅ Yes              | https://git.chainmaker.org.cn/chainmaker/issue/-/issues/924  | --                                                           |
| C2     | Chainmaker | transactions pool is stopped                                 | ✅ Yes              | https://git.chainmaker.org.cn/chainmaker/issue/-/issues/1437 | --                                                           |
| C3     | Chainmaker | The config information in the log is different from the config files | ❌ No               | https://git.chainmaker.org.cn/chainmaker/issue/-/issues/1301 | Missed because the LLM current can't match the exact log entity with the config entities. |
| C4     | Chainmaker | Inconsistency between results                                | ✅ Yes              | https://git.chainmaker.org.cn/chainmaker/issue/-/issues/1221 | --                                                           |
| C5     | Chainmaker | transactions cannot be packeted into blocks                  | ✅ Yes              | https://git.chainmaker.org.cn/chainmaker/issue/-/issues/1408 | --                                                           |
| E1     | Ethereum   | BAD BLOCK and invalid merkle root                            | ✅ Yes              | https://github.com/ethereum/go-ethereum/issues/32386         | --                                                           |
| E2     | Ethereum   | beacon sync error                                            | ✅ Yes              | https://github.com/ethereum/go-ethereum/issues/29916         |                                                              |
| E3     | Ethereum   | TestBlobTxWithoutSidecar gets stuck                          | ✅ Yes              | https://github.com/ethereum/go-ethereum/issues/32290         | --                                                           |
| E4     | Ethereum   | missing links in DB                                          | ❌ No               | https://github.com/ethereum/go-ethereum/issues/30119         | Missed due to LLM cannot knwo that the full links of block hash and block number |
| E5     | Ethereum   | different transaction hash                                   | ✅ Yes              | https://github.com/ethereum/go-ethereum/issues/31231         | --                                                           |

Legend: ✅ = Detected, ❌ = Missed

---

## Summary

- **Total cases:** 15  
- **Detected:** 13  
- **Missed:** 2 (C3 and E4)  
- **False Positives:** 0 
