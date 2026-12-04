# Graph Report - croc-desktop  (2026-12-04)

## Corpus Check
- 406 files · ~296,724 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 54 file(s) not represented in the graph (top: .csv 30, (none) 11, .woff2 3)

## Summary
- 4400 nodes · 15091 edges · 196 communities (146 shown, 50 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 1393 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `568cc5e2`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- monitor.ts
- service_test.go
- testing.T
- RunsPanel.tsx
- DefaultConfig
- os.File
- runexport.go
- codephrase_test.go
- ExitCoder
- sync.Mutex
- croc_test.go
- Client
- utils.go
- transferAttemptState
- time.Time
- Relays
- api.ts
- runStore
- send
- .sendData
- Send
- handleMultiError
- recordedBenchmarks
- run/main.go
- formatTransferDirection
- io.Reader
- Host
- tailcat.go
- storeclient/client.go
- Comm
- lookup
- Command
- README.md
- net.Conn
- webrelay_test.go
- .prepareFishFlags
- Root
- DiskUsage
- DurationFlag
- locoBackend
- frontend/package.json
- saveBestPublicRelay
- newTestApp
- clientDeps
- pakekey.go
- help.go
- flag.go
- progressiveTestClient
- service.go
- vars
- wails.d.ts
- compression.ts
- steps
- sharedSSHServer
- Output
- crypt.go
- .startDownload
- bigFile
- GetConfigDir
- Context
- helpers.mjs
- Logger
- proxy.go
- runBenchVariant
- app.ts
- terminalHub
- lan_test.go
- New
- monitorReport
- tcp_test.go
- i18n/index.ts
- App
- utils_test.go
- flag.FlagSet
- FileRow.tsx
- sim.go
- newClient
- HashFileCtx
- compress/models.ts
- NewProgress
- .ExportRunsReport
- useT
- unzipDirectoryFromReaderWithLimit
- Server
- Codec
- primed
- transferManager
- generate
- testing.B
- EncodeChunk
- time.Duration
- .updateState
- gen.go
- StringSliceFlag
- ChunkRef
- waitForPort
- compilerOptions
- .golangci.yml
- Args
- BenchmarkView.tsx
- buildCrocOptions
- Design — croc GUI
- .RunContext
- updateCommand
- SendView.tsx
- stop
- sshConnServer
- ConnBlob
- newStoredCallbacks
- App.tsx
- install.sh
- publish-release
- with
- RunContext
- FileInfo
- startTerminal
- Client
- adaptiveTransfer
- controllerFacts
- Decompress
- .processMessage
- logEntry
- croc-desktop/models.ts
- steps
- hostPAKE
- New
- relayState
- tailcatDataListener
- stop
- install.ps1
- .StartContext
- runRecord
- commandCategory
- Parse
- techniquePreset
- logManager
- tailcatDataTransport
- updateversion_test.go
- mnemonicode_test.go
- croc/models.ts
- NewApp
- newNetstack
- publish-homebrew
- SSH terminal sharing
- Encrypted stored transfers
- normalizeCodeInput
- historyFile
- build
- include
- recordedFinalRow
- Third-Party Notices
- historyManager
- .prettierrc.json
- on
- chunkStats
- transferLifecycle
- Testing
- ErrorFormatter
- errRequiredFlags
- resettableReadCloser
- pakeHandshakeError
- tailcatProtocolError
- transferDisconnectError
- run.sh
- Browser E2E tests
- compressionSummary
- sanitizedError
- relayAdmissionError
- croc-desktop
- cli/README.md
- wordlists/README.md
- prepare-sources-tarball.sh
- upload-src-tarball.sh
- summarize/main.go
- scripts
- croc.go
- rootLock
- .ServeHTTP

## God Nodes (most connected - your core abstractions)
1. `Client` - 96 edges
2. `useT()` - 79 edges
3. `App` - 72 edges
4. `Comm` - 70 edges
5. `Service` - 51 edges
6. `t()` - 49 edges
7. `Host` - 48 edges
8. `transferAttemptState` - 43 edges
9. `NewApp()` - 39 edges
10. `New()` - 39 edges

## Surprising Connections (you probably didn't know these)
- `Layout` --references--> `relay()`  [INFERRED]
  e2e/README.md → third_party/croc/src/cli/cli.go
- `Protocol and trust model` --references--> `relay()`  [INFERRED]
  third_party/croc/src/docs/SSH_SHARING.md → third_party/croc/src/cli/cli.go
- `main()` --calls--> `EncodeChunk()`  [EXTRACTED]
  bench/blocksim/main.go → third_party/croc/src/compress/codec.go
- `runQuickBenchmark()` --calls--> `Generate()`  [EXTRACTED]
  benchmark.go → bench/datasets/gen.go
- `prepareCompareSource()` --calls--> `Generate()`  [EXTRACTED]
  compare.go → bench/datasets/gen.go

## Import Cycles
- None detected.

## Communities (196 total, 50 thin omitted)

### Community 0 - "monitor.ts"
Cohesion: 0.13
Nodes (26): ChunkRecord, ConnStats, Decision, Explanation, MonitorEvent, SecurityInfo, Stage, Bars() (+18 more)

### Community 1 - "service_test.go"
Cohesion: 0.17
Nodes (32): storedFixture, testClock, New(), claimTransfer(), commitTransfer(), createFixture(), createFixtureDownloads(), createFixtureOptions() (+24 more)

### Community 2 - "testing.T"
Cohesion: 0.02
Nodes (143): startSink(), TestProxyLimitsWireRate(), benchTempDirs(), TestCancelBenchmarkLeavesNoTempDir(), capturedRelayConfig, TestWireFieldNames(), applyRememberedSendOptions(), newApp() (+135 more)

### Community 3 - "RunsPanel.tsx"
Cohesion: 0.21
Nodes (17): RunRecord, COLUMNS, Kpi(), RunsPanel(), RunsPanelProps, BASELINE, filterRuns(), key() (+9 more)

### Community 4 - "DefaultConfig"
Cohesion: 0.22
Nodes (18): controllerFacts, DefaultConfig(), Config, NewController(), obs(), TestExploresUnmeasuredCandidate(), TestLinkEstimateCappedWhenAllSendsAbsorbed(), TestLinkEstimateIgnoresZeroSendDuration() (+10 more)

### Community 5 - "os.File"
Cohesion: 0.12
Nodes (15): Config, WindowSize, HandshakeError(), normalizeWindowSize(), Run(), init(), sshHandshakeError(), watchWindowChanges() (+7 more)

### Community 6 - "runexport.go"
Cohesion: 0.31
Nodes (15): reportMeta, barChart(), csvSafe(), esc(), groupKey(), mixChart(), onOff(), runLabel() (+7 more)

### Community 7 - "codephrase_test.go"
Cohesion: 0.15
Nodes (14): failingReader, zeroReader, GenerateForRelay(), generateForRelay(), RelayIndex(), roomName(), sshRoomName(), TestGenerateForRelayUsesNormalCodes() (+6 more)

### Community 8 - "ExitCoder"
Cohesion: 0.67
Nodes (3): ExitCoder, Exit(), NewExitError()

### Community 9 - "sync.Mutex"
Cohesion: 0.23
Nodes (3): startupTiming, brokerReader, inputBroker

### Community 10 - "croc_test.go"
Cohesion: 0.08
Nodes (51): testRelay, Debug(), GetFilesInfo(), cancelClients(), cancelWhenTransferReady(), createTestFile(), freeConsecutiveTestPorts(), freeConsecutiveTestPortsForHost() (+43 more)

### Community 11 - "Client"
Cohesion: 0.08
Nodes (16): TestChunkFitsDeclaredFileSize(), chunkFits(), decryptLocalProbePayload(), encryptLocalProbePayload(), generateReconnectRoom(), Client, isFatalSenderRouteError(), isTransferDisconnectError() (+8 more)

### Community 12 - "utils.go"
Cohesion: 0.06
Nodes (32): exactPathExcluded(), allZero(), ChunkRangesContain(), ChunkRangesToChunks(), copyWithExtractedSizeLimit(), GetInput(), IsLocalIP(), LocalIP() (+24 more)

### Community 13 - "transferAttemptState"
Cohesion: 0.10
Nodes (8): tailcatAttemptState, tailcatDataBundle, tailcatDialResult, transferAttemptState, relayRampIndices(), stagedRelayIndices(), tailcatBundlePath(), validateTailcatBundle()

### Community 14 - "time.Time"
Cohesion: 0.11
Nodes (20): claimResponse, completeResponse, Config, createRequest, createResponse, creationWindow, metadata, state (+12 more)

### Community 15 - "Relays"
Cohesion: 0.18
Nodes (17): selectBestPublicRelay(), selectPublicRelay(), TestSelectBestPublicRelay(), TestSelectBestPublicRelayHonorsCommandCancellation(), TestSelectPublicRelayCacheHitBypassesProbes(), TestSelectPublicRelayIgnoresCacheWriteFailure(), TestSelectPublicRelayReplacesInvalidCache(), Probe (+9 more)

### Community 16 - "api.ts"
Cohesion: 0.06
Nodes (43): App, AppInfo, AppStrict, BenchProgress, CandidateState, CompareResult, CompressionSummary, ControllerConfig (+35 more)

### Community 17 - "runStore"
Cohesion: 0.32
Nodes (3): runRecord, runStore, seriesPoint

### Community 18 - "send"
Cohesion: 0.18
Nodes (13): assignPublicRelay(), assignPublicRelayForCode(), getSendConfigFile(), makeTempFileWithString(), resolveSendSharedSecret(), saveConfig(), send(), shouldExitForUnixSendCode() (+5 more)

### Community 19 - ".sendData"
Cohesion: 0.23
Nodes (6): requestedChunkQueue, newRequestedChunkQueue(), TestRequestedChunkQueueCompletesEmptyRequest(), TestRequestedChunkQueueHonorsResumeRanges(), TestRequestedChunkQueueLateWorkersClaimExactlyOnce(), ChunkRangesCount()

### Community 20 - "Send"
Cohesion: 0.08
Nodes (25): fileInfoManifestHeader, fileInfoManifestLimits, incomingFileManifest, SenderInfo, emitChunkedSenderInfo(), fileInfoManifestHeaderFromSenderInfo(), assertManifestCleared(), encryptedManifestRoundTrip() (+17 more)

### Community 21 - "handleMultiError"
Cohesion: 0.22
Nodes (5): exitError, MultiError, multiError, HandleExitCoder(), handleMultiError()

### Community 22 - "recordedBenchmarks"
Cohesion: 0.40
Nodes (4): recordedBenchmarks, recordedFinalRow, recordedLitRow, recordedRelayRow

### Community 23 - "run/main.go"
Cohesion: 0.22
Nodes (13): TestCPUSecondsNilIsZero(), TestCPUSecondsOfBusyChild(), check(), cpuSeconds(), datasetSize(), fileHash(), main(), parseMix() (+5 more)

### Community 25 - "io.Reader"
Cohesion: 0.12
Nodes (11): detachReader, copyStdinContext(), getStdin(), getStdinContext(), TestCopyStdinContextCancelsAndRemovesTemporaryFile(), decompress(), TestDetachReaderImmediate(), TestDetachReaderImmediateControlC() (+3 more)

### Community 26 - "Host"
Cohesion: 0.09
Nodes (20): Host, HostConfig, hostDeps, HostEvent, hostTransport, invitation, Role, roleGrant (+12 more)

### Community 27 - "tailcat.go"
Cohesion: 0.05
Nodes (13): closeWriter, DERPMapCache, DERPMapURL, expandForServer, memDERPMapCache, memDERPMapEntry, PickBestRegion(), PickBestRegion() (+5 more)

### Community 28 - "storeclient/client.go"
Cohesion: 0.11
Nodes (39): waitListening(), claimResponse, Client, completeResponse, createRequest, createResponse, downloadSession, downloadState (+31 more)

### Community 29 - "Comm"
Cohesion: 0.06
Nodes (24): proxySettings, peerDiscoveryResult, rawRelayDialResult, receiverRelayAttempt, relayControlResult, TestProxySettingsBelongToTransfer(), roomAdmission, dialProxyContext() (+16 more)

### Community 30 - "lookup"
Cohesion: 0.20
Nodes (10): localLookupIP(), localLookupIPContext(), lookup(), remoteLookupIP(), remoteLookupIPContext(), ResolveRelayAddress(), TestLocalLookupIP(), TestLookupFunction() (+2 more)

### Community 31 - "Command"
Cohesion: 0.07
Nodes (24): ActionFunc, AfterFunc, Author, BashCompleteFunc, BeforeFunc, Command, CommandCategories, commandCategories (+16 more)

### Community 32 - "README.md"
Cohesion: 0.05
Nodes (37): 1. Correction, 2. Warning, 3. Temporary Ban, 4. Permanent Ban, Attribution, Contributor Covenant Code of Conduct, Enforcement, Enforcement Guidelines (+29 more)

### Community 33 - "net.Conn"
Cohesion: 0.06
Nodes (35): dialResult, productionTailcatListener, blockingSSHServer, pathTracker, Prepared, sessionIdentities, sharedOwner, newTailcatBundle() (+27 more)

### Community 34 - "webrelay_test.go"
Cohesion: 0.05
Nodes (44): modifyOptionsForPlatform(), modifyOptionsForPlatform(), modifyOptionsForPlatform(), isMobileGOOS(), main(), umamiEvent, UmamiReporter, NewUmamiReporter() (+36 more)

### Community 35 - ".prepareFishFlags"
Cohesion: 0.31
Nodes (3): escapeSingleQuotes(), fishAddFileFlag(), prefixedValues()

### Community 36 - "Root"
Cohesion: 0.21
Nodes (3): Root, native(), splitPath()

### Community 37 - "DiskUsage"
Cohesion: 0.09
Nodes (12): elapsed(), tick(), DiskUsage, NewDiskUsage(), NewDiskUsage(), NewDiskUsage(), statFSAvailableBytes(), statFSFreeBytes() (+4 more)

### Community 38 - "DurationFlag"
Cohesion: 0.06
Nodes (7): BoolFlag, DurationFlag, IntFlag, StringFlag, lookupDuration(), flagFromEnvOrFile(), flagNames()

### Community 39 - "locoBackend"
Cohesion: 0.16
Nodes (9): locoBackend, AddrForNodeKey(), EncodeMeowPing(), ParseMeowPing(), nodeHasAddr(), nodePublicAsDiscoPublic(), pfxOf(), tcAddrForKey() (+1 more)

### Community 40 - "frontend/package.json"
Cohesion: 0.08
Nodes (32): dependencies, react@^18.3.1, react-dom@^18.3.1, @wailsio/runtime@^3.0.0-alpha2.117, devDependencies, eslint@^10.7.0, @eslint/js@^10.0.1, eslint-plugin-react-hooks@^7.1.1 (+24 more)

### Community 41 - "saveBestPublicRelay"
Cohesion: 0.31
Nodes (9): clearBestPublicRelay(), clearBestPublicRelayOnSendError(), getBestRelayCacheFile(), loadBestPublicRelay(), saveBestPublicRelay(), TestBestPublicRelayCacheUsesAddressAndCurrentPoolOrder(), TestRelayConnectionErrorClearsOnlyGeneratedPublicCache(), TestWritePrivateConfigFile() (+1 more)

### Community 42 - "newTestApp"
Cohesion: 0.11
Nodes (26): TestFolderTransfer(), TestHistoryAndLogsClear(), newTestApp(), newTestAppDefault(), newTestAppWithLocal(), TestDeclineTransfer(), TestFileTransfer(), TestTextTransfer() (+18 more)

### Community 43 - "clientDeps"
Cohesion: 0.14
Nodes (17): ClientConfig, clientDeps, joinAttemptResult, joinClient, JoinEvent, JoinState, TransportMode, Join() (+9 more)

### Community 44 - "pakekey.go"
Cohesion: 0.16
Nodes (13): Context, Confirm(), confirmationTag(), Derive(), frame(), Keys, Identities(), Init() (+5 more)

### Community 45 - "help.go"
Cohesion: 0.18
Nodes (14): helpRow, completionColorWriter, printHelp(), printHelpCustom(), renderAppHelp(), renderCommandHelp(), renderCommands(), renderFlags() (+6 more)

### Community 46 - "flag.go"
Cohesion: 0.12
Nodes (16): DocGenerationFlag, RequiredFlag, Serializer, flagStringSliceField(), flagValue(), formatDefault(), Flag, hasFlag() (+8 more)

### Community 47 - "progressiveTestClient"
Cohesion: 0.31
Nodes (8): progressiveTestClient(), progressiveTestFile(), TestDefaultHashUsesXXHashWithProgressivePeer(), TestExactHashDecisionIsConsumed(), TestPreparedSourceMutationIsRejected(), TestProgressiveHashPreservesSymlinkSemantics(), TestRequestedImohashFallsBackToXXHashForLegacyPeer(), TestRequestedImohashNegotiatesV2AndPreparesLazily()

### Community 48 - "service.go"
Cohesion: 0.19
Nodes (11): bearer(), capabilityMatches(), methodNotAllowed(), minTime(), remainingDownloadsHeader(), sameOriginRequest(), validID(), valueOrEmpty() (+3 more)

### Community 49 - "vars"
Cohesion: 0.07
Nodes (33): cmds, summary, task, vars, cmds, summary, includes, android (+25 more)

### Community 51 - "compression.ts"
Cohesion: 0.10
Nodes (35): CodecBar(), codecColor(), useCodecLabel(), CodecTimeline(), CompressionPanel(), Stat(), LiveSpeedChart(), ControllerPanel() (+27 more)

### Community 52 - "steps"
Cohesion: 0.09
Nodes (30): name, runs-on, steps, CROC_TEST_CLI, GOBIN, name, runs-on, steps (+22 more)

### Community 53 - "sharedSSHServer"
Cohesion: 0.08
Nodes (23): testBuffer, testServerEvents, lockedBuffer, sharedSSHServer, sshTestClient, serveTestSSH(), startTestSSH(), TestRunPinnedInteractiveSession() (+15 more)

### Community 54 - "Output"
Cohesion: 0.07
Nodes (45): storeReceipt, loggerWriter, receive(), formatShellAssignment(), formatSSHJoinCommand(), formatUnixSSHCodeMessage(), TestFormatShellAssignmentEscapesApostrophes(), TestFormatSSHJoinCommand() (+37 more)

### Community 55 - "crypt.go"
Cohesion: 0.07
Nodes (39): admissionLimiter, fastAdmissionRequest, handshakeResult, RelayCapabilitySet, roomInfo, roomMap, server, Decrypt() (+31 more)

### Community 56 - ".startDownload"
Cohesion: 0.14
Nodes (22): roundTripFunc, OpenRoot(), TestRootAtomicWriteAndRename(), TestRootConcurrentFilesystemMutationCannotEscape(), TestRootRenameReplacesFinalSymlinkNotTarget(), TestRootWriteResistsParentReplacement(), BenchmarkStoredChunkUploadConcurrency(), mustReadFile() (+14 more)

### Community 57 - "bigFile"
Cohesion: 0.09
Nodes (40): clearUnfinishedProgress(), Exists(), FindOpenPorts(), HashFile(), HighwayHashFile(), IMOHashFile(), imoHashV2File(), MD5HashFile() (+32 more)

### Community 58 - "GetConfigDir"
Cohesion: 0.25
Nodes (8): historyPath(), logPath(), runsPath(), getReceiveConfigFile(), getConfigFile(), init(), TestGetConfigFile(), GetConfigDir()

### Community 59 - "Context"
Cohesion: 0.11
Nodes (18): Context, lookupFlag(), lookupFlagSet(), makeFlagNameVisitor(), determinePass(), getClassicConfigFile(), setDebugLevel(), TestDeterminePassTrimsEnvValue() (+10 more)

### Community 60 - "helpers.mjs"
Cohesion: 0.13
Nodes (16): APP_URL, fixtureDir(), freshAppPage(), PIXEL_PNG, spawnPeer(), uniqueCode(), WORK_DIR, writeFixture() (+8 more)

### Community 61 - "Logger"
Cohesion: 0.09
Nodes (15): Logger, configuredLevel(), Debug(), Debugf(), Error(), Errorf(), GetLevel(), Info() (+7 more)

### Community 62 - "proxy.go"
Cohesion: 0.23
Nodes (6): closeWrite(), New(), NewLink(), NewOnLink(), Link, Proxy

### Community 63 - "runBenchVariant"
Cohesion: 0.10
Nodes (18): freePorts(), inDir(), runBenchVariant(), runQuickBenchmark(), sha256File(), startBenchRelays(), TestInDirRestoresAfterPanic(), TestQuickBenchmarkTextAdaptiveSendsFewerBytes() (+10 more)

### Community 64 - "app.ts"
Cohesion: 0.04
Nodes (16): $$createType14, $$createType17, $$createType18, $$createType3, $$createType4, $$createType7, $$createType9, GetHistory() (+8 more)

### Community 65 - "terminalHub"
Cohesion: 0.11
Nodes (18): attachment, byteRing, memoryPTY, terminalHub, TestHostCloseWaitsForSessionsAndReturnsStableError(), TestStartHostCleansUpTerminalWhenTransportFails(), TestStartHostUsesDefaultAuthorizationTTLAndClosesWorkers(), TestAttachLocalTerminalControlCStopsHost() (+10 more)

### Community 66 - "lan_test.go"
Cohesion: 0.40
Nodes (3): TestLanAddressesAreUsableIPv4(), TestPickLanAddresses(), pickLanAddresses()

### Community 67 - "New"
Cohesion: 0.12
Nodes (26): TestDiscoverReceivePeersTimesOut(), TestReconnectRetryEligibility(), TestSenderWaitsPastAlternateRouteTimeoutAfterRouteIsReady(), newStop(), readStagedMessages(), stagedTestBundle(), stagedTestClient(), stagedTestClientWithTransport() (+18 more)

### Community 68 - "monitorReport"
Cohesion: 0.07
Nodes (25): CandidateState, chunkStats, fakeSource, monitorEvent, monitorPoller, monitorReport, appendSeries(), costs() (+17 more)

### Community 69 - "tcp_test.go"
Cohesion: 0.08
Nodes (68): TestMain(), TestMain(), startRelays(), TestStartRelaysReportsBusyPort(), cmdRelay(), serverOptsFunc, parseRelayPorts(), relay() (+60 more)

### Community 70 - "i18n/index.ts"
Cohesion: 0.18
Nodes (13): CameraScan(), errMsg(), availableLanguages, emit(), getLanguage(), listeners, locales, Messages (+5 more)

### Community 71 - "App"
Cohesion: 0.05
Nodes (5): App, benchState, protocolFacts, decodeQrText(), parseThrottleMbps()

### Community 72 - "utils_test.go"
Cohesion: 0.11
Nodes (26): createTestZipWithModTime(), createZipWithEntries(), forgeCentralDirectoryUncompressedSize(), TestUnzipDirectory(), TestUnzipDirectoryRejectsExpansionBeyondArchiveSize(), TestUnzipDirectoryRejectsPathTraversal(), TestUnzipDirectoryRejectsPortablePathHazards(), TestUnzipDirectoryRejectsSymlinkParentEscape() (+18 more)

### Community 73 - "flag.FlagSet"
Cohesion: 0.16
Nodes (10): iterativeParser, copyFlag(), normalizeFlags(), lookupBool(), flagSet(), lookupInt(), lookupString(), isSplittable() (+2 more)

### Community 74 - "FileRow.tsx"
Cohesion: 0.16
Nodes (20): archiveExts, docExts, FileIconKind, fileIconKind(), FilePreview(), FileRow(), FileTypeIcon(), IconGlyph() (+12 more)

### Community 75 - "sim.go"
Cohesion: 0.17
Nodes (30): TestMoreLanesNeverSlowerThanOneOnFastLink(), TestReplayLanesOneLaneMatchesSerial(), TestProfileMeasuresShortEncodes(), TestProfileWireSizesMatchEncoder(), BestFixedLanes(), Fixed(), FixedLanes(), Oracle() (+22 more)

### Community 76 - "newClient"
Cohesion: 0.09
Nodes (29): TransportMode, baseOptions(), cmdRecv(), cmdSend(), fatal(), main(), transferFlags(), usage() (+21 more)

### Community 77 - "HashFileCtx"
Cohesion: 0.16
Nodes (16): HashFileCtx(), HighwayHashReader(), IMOHashReader(), IMOHashReaderFull(), imoHashV2Offsets(), imoHashV2Reader(), MD5HashReader(), XXHashReader() (+8 more)

### Community 78 - "compress/models.ts"
Cohesion: 0.11
Nodes (14): CandidateState, Codec, CodecHuffman, CodecS2, CodecStored, CodecZstd, CodecZstdBest, $zero (+6 more)

### Community 79 - "NewProgress"
Cohesion: 0.10
Nodes (23): ProgressConfig, displayWidthPrefix(), FitProgressDescription(), NewProgress(), ProgressDescription(), progressDescriptionWidth(), progressTheme(), progressWriter() (+15 more)

### Community 81 - "useT"
Cohesion: 0.17
Nodes (28): compressionSavingsPct(), formatBytes(), SeriesPoint, ConnectionsPanel(), DecisionLog(), KINDS, ProtocolTimeline(), SecurityPanel() (+20 more)

### Community 82 - "unzipDirectoryFromReaderWithLimit"
Cohesion: 0.13
Nodes (20): Kind, CollisionKey(), ForbiddenComponent(), Entry, hasWindowsVolume(), isWindowsDeviceName(), Normalize(), BenchmarkValidateEntries200K() (+12 more)

### Community 83 - "Server"
Cohesion: 0.22
Nodes (6): PingForTest(), WaitForDERPForTest(), Server, mkLogger(), TestHalfClose(), TestTailcat()

### Community 84 - "Codec"
Cohesion: 0.14
Nodes (6): entropy(), codecStat, Controller, Stats, Entropy(), TestEntropyBounds()

### Community 85 - "primed"
Cohesion: 0.12
Nodes (22): primed(), TestChooseFastLinkStored(), TestChooseIncompressibleStored(), TestChooseSlowLinkCompressible(), TestLinkEstimateSurvivesFastOutliers(), TestProbeRefreshesRatioAndSwitchesBack(), TestProbeRotatesThroughCandidates(), TestRatioJumpMakesOtherCodecsUnmeasured() (+14 more)

### Community 86 - "transferManager"
Cohesion: 0.08
Nodes (14): AcceptRequest, acceptPayload, fileEntry, transferManager, TestBuildHistoryItem(), TestBuildHistoryItemFileCap(), notify(), withProxySettings() (+6 more)

### Community 87 - "generate"
Cohesion: 0.40
Nodes (6): Generate(), generate(), TestGenerate(), TestGeneratePropagatesRandomSourceErrors(), GetRandomName(), TestGetRandomName()

### Community 88 - "testing.B"
Cohesion: 0.18
Nodes (14): BenchmarkFrameWrite(), benchmarkFrameWriter(), compress(), CompressWithOption(), BenchmarkCompressLevelMinusTwo(), BenchmarkCompressLevelMinusTwoBinary(), BenchmarkCompressLevelNine(), BenchmarkCompressLevelNineBinary() (+6 more)

### Community 89 - "EncodeChunk"
Cohesion: 0.16
Nodes (18): main(), receiveStats, TestElapsedResolvesShortWork(), DecodeChunk(), EncodeChunk(), Codec, samples(), TestCodecString() (+10 more)

### Community 90 - "time.Duration"
Cohesion: 0.14
Nodes (13): elapsed(), tick(), probeResult, Elapsed(), Tick(), Elapsed(), Tick(), altRun() (+5 more)

### Community 91 - ".updateState"
Cohesion: 0.12
Nodes (14): askReceiveOverwrite(), formatDescription(), normalizeReceiveFilePath(), normalizeReceiveFolder(), TestHostilePortableDestinationNamesRejected(), validateReceiveMetadata(), validateReceiveSymlinkTarget(), TestNormalizeReceiveFolderAllowsSSHSubstrings() (+6 more)

### Community 92 - "gen.go"
Cohesion: 0.15
Nodes (19): main(), Generate(), Kind, deflateRatio(), TestAltBlocksAlternate(), TestAltSmallerThanOneBlock(), TestGenerateSizes(), TestKindsHaveExpectedCompressibility() (+11 more)

### Community 93 - "StringSliceFlag"
Cohesion: 0.12
Nodes (4): StringSlice, StringSliceFlag, lookupStringSlice(), NewStringSlice()

### Community 94 - "ChunkRef"
Cohesion: 0.13
Nodes (29): ChunkCipher, aeadFor(), chunkAAD(), ChunkRefs(), decodeManifest(), derive(), GenerateTransferID(), ChunkRef (+21 more)

### Community 95 - "waitForPort"
Cohesion: 0.60
Nodes (4): waitForPort(), newRelayManager(), TestRelayPasswordDefault(), TestRelayStartStop()

### Community 96 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, isolatedModules, jsx, lib, module, moduleResolution, noEmit, noFallthroughCasesInSwitch (+8 more)

### Community 97 - ".golangci.yml"
Cohesion: 0.13
Nodes (16): generated, paths, rules, formatters, enable, exclusions, linters, default (+8 more)

### Community 99 - "BenchmarkView.tsx"
Cohesion: 0.11
Nodes (26): BenchResult, HistoryItem, RecordedFinalRow, compareRun(), DATASET_ORDER, finalSpeedups(), groupByKind(), RunComparison (+18 more)

### Community 100 - "buildCrocOptions"
Cohesion: 0.11
Nodes (18): SavedCode, Settings, techniquePreset, TestDesktopKeepsRelayAndLANTransport(), techniquePresetList(), buildCrocOptions(), defaultSettings(), loadSettings() (+10 more)

### Community 101 - "Design — croc GUI"
Cohesion: 0.11
Nodes (17): Compression evidence components (2026-12-03), CTA voice, Design — croc GUI, Exports, Genre, Logo, Macrostructure family, Microinteractions stance (+9 more)

### Community 102 - ".RunContext"
Cohesion: 0.13
Nodes (28): helpPrinter, helpPrinterCustom, requiredFlagsErr, HandleAction(), checkRequiredFlags(), NewContext(), newMultiError(), checkCommandCompletions() (+20 more)

### Community 103 - "updateCommand"
Cohesion: 0.05
Nodes (59): releaseVersion, roundTripFunc, transferVersionChecker, updateRoundTripper, versionCheckCache, versionCheckHandle, versionCheckResult, TestStoredSendHonorsCommandCancellation() (+51 more)

### Community 104 - "SendView.tsx"
Cohesion: 0.16
Nodes (21): copyToClipboard(), Technique, CodeDisplay(), DropZone(), ComparePanel(), ChunkStream(), LiveDetails(), Tab (+13 more)

### Community 107 - "ConnBlob"
Cohesion: 0.14
Nodes (13): ConnBlob, ConnInfo, NodePublic, wireConnInfo, wireNode, wireRegion, NewClient(), ParseConnBlob() (+5 more)

### Community 108 - "newStoredCallbacks"
Cohesion: 0.40
Nodes (5): newStoredCallbacks(), TestStoredCallbacksClearPreviousLine(), TestStoredCallbacksClearUnicodeLineByDisplayWidth(), TestStoredCallbacksQuiet(), TestStoredCallbacksUseAggregateMultiFileProgress()

### Community 109 - "App.tsx"
Cohesion: 0.09
Nodes (36): AcceptPayload, DonePayload, onEvent(), OverwritePayload, ProgressPayload, RelayState, TransferStateName, App() (+28 more)

### Community 110 - "install.sh"
Cohesion: 0.41
Nodes (12): curl_gh(), detect_platform(), download_asset(), error(), get_latest_version(), info(), install_linux_appimage(), install_macos_dmg() (+4 more)

### Community 111 - "publish-release"
Cohesion: 0.17
Nodes (12): env, APP_VERSION, jobs, publish-release, name, permissions, contents, if (+4 more)

### Community 112 - "with"
Cohesion: 0.15
Nodes (13): with, body, cache, cache-dependency-path, fail_on_unmatched_files, fetch-depth, files, generate_release_notes (+5 more)

### Community 113 - "RunContext"
Cohesion: 0.67
Nodes (3): main(), Run(), RunContext()

### Community 114 - "FileInfo"
Cohesion: 0.07
Nodes (24): FileInfo, fileInfoManifestBatch, filePreparationScratch, GetFilesInfoContext(), GetFilesInfoWithExactExclusions(), GetFilesInfoWithExactExclusionsContext(), gitWalk(), isChild() (+16 more)

### Community 115 - "startTerminal"
Cohesion: 0.26
Nodes (7): terminalProcess, fmtError(), loginShell(), newTerminalProcess(), signalProcessGroup(), startTerminal(), terminalCommand()

### Community 116 - "Client"
Cohesion: 0.22
Nodes (4): Client, PingResult, IsMeowedPacket(), IsMeowPacket()

### Community 117 - "adaptiveTransfer"
Cohesion: 0.10
Nodes (37): TestLastTechniqueRemembered(), TestRefusedStartDoesNotOverwriteRememberedTechnique(), TestTechniquePresets(), adaptiveTransfer(), mixedContent(), TestAdaptiveTransferHashMatches(), TestEmptyAndTinyFile(), TestLegacyPeerUsesHuffman() (+29 more)

### Community 119 - "Decompress"
Cohesion: 0.24
Nodes (12): Compress(), Decompress(), DecompressTo(), BenchmarkTransferChunkDecompression(), TestCompress(), TestDecompressAllowsEmptyOutputAtZeroLimit(), TestDecompressRejectsMalformedInput(), TestDecompressRejectsNegativeLimit() (+4 more)

### Community 120 - ".processMessage"
Cohesion: 0.10
Nodes (13): monitor, ChunkRecord, newMonitor(), stageForMessage(), isPublicIP(), peerIP(), preferredPeerIP(), preferredPublicIP() (+5 more)

### Community 122 - "croc-desktop/models.ts"
Cohesion: 0.05
Nodes (27): GetProtocolFacts(), GetRelayState(), AppInfo, $$createType1, $$createType10, $$createType12, $$createType14, $$createType16 (+19 more)

### Community 123 - "steps"
Cohesion: 0.27
Nodes (11): steps, EXTRA_TAGS, GH_TOKEN, steps, steps, env, if, name (+3 more)

### Community 124 - "hostPAKE"
Cohesion: 0.11
Nodes (34): authorization, authorizationRequest, clientSessionConfig, sshOffer, Transport, SSHComponents, ParseSSH(), attachRelaySSH() (+26 more)

### Community 125 - "New"
Cohesion: 0.07
Nodes (41): firstFrameObserver, RoomProtocol, New(), assertTimeoutError(), TestComm(), TestReceiveAllowsLargeMessage(), TestReceiveRejectsOversizedMessage(), TestReceiveWithDeadlineClampsMessageBodyRead() (+33 more)

### Community 127 - "tailcatDataListener"
Cohesion: 0.07
Nodes (11): fakeTailcatTransport, preparingTailcatTransport, productionTailcatDataTransport, tailcatDataListener, tailcatListenResult, tailcatPreparingTransport, unavailableTestDataTransport, tailcatBuildConfig() (+3 more)

### Community 129 - "install.ps1"
Cohesion: 0.56
Nodes (9): Download-Msi(), Get-AssetName(), Get-GhHeaders(), Get-LatestVersion(), Install-Msi(), Main(), Write-Err(), Write-Info() (+1 more)

### Community 130 - ".StartContext"
Cohesion: 0.15
Nodes (10): PrivateKey, EncodeMeowed(), createEngine(), newLocoBackend(), NewPrivateKey(), nodePrivateAsDiscoPrivate(), TestRemoveAllowedClient(), Croc-local changes (+2 more)

### Community 133 - "commandCategory"
Cohesion: 0.22
Nodes (3): CommandsByName, FlagsByName, lexicographicLess()

### Community 134 - "Parse"
Cohesion: 0.16
Nodes (17): Components, Format, effWordSequence(), GenerateSSH(), generateWords(), isLowercaseListWord(), isLowercaseWord(), lowercaseWords() (+9 more)

### Community 136 - "logManager"
Cohesion: 0.11
Nodes (5): logEntry, logManager, relayManager, relayState, Ignore()

### Community 137 - "tailcatDataTransport"
Cohesion: 0.12
Nodes (6): connCounter, fakeTailcatListener, tailcatClientState, tailcatDataTransport, countingConn, defaultTailcatDataTransport()

### Community 138 - "updateversion_test.go"
Cohesion: 0.33
Nodes (8): main(), normalizeVersion(), run(), stampVersion(), assertFileContents(), TestNormalizeVersion(), TestStampVersion(), TestStampVersionRejectsUnexpectedFiles()

### Community 139 - "mnemonicode_test.go"
Cohesion: 0.39
Nodes (7): EncodeWordList(), TestEncodeWordList(), TestEncodeWordListBoundaryValues(), TestEncodeWordListCapacityHandling(), TestEncodeWordListConsistency(), TestWordsRequired(), WordsRequired()

### Community 141 - "croc/models.ts"
Cohesion: 0.19
Nodes (4): ConnStats, SecurityInfo, Stage, Technique

### Community 142 - "NewApp"
Cohesion: 0.05
Nodes (60): TestEmitWiringDeliversEvents(), TestGetDefaultDownloadDir(), TestGetFileDataURLTooLarge(), TestGetQrPng(), TestIsTransferRunningAndConcurrentSend(), TestNormalizeCodeViaApp(), TestPathsIsDir(), TestSaveSettingsInvalidThrottle() (+52 more)

### Community 147 - "publish-homebrew"
Cohesion: 0.29
Nodes (7): TAP_GITHUB_TOKEN, publish-homebrew, env, if, name, needs, runs-on

### Community 149 - "SSH terminal sharing"
Cohesion: 0.29
Nodes (6): Host and join, Join from a browser, Protocol and trust model, Reconnection, Security properties and limits, SSH terminal sharing

### Community 150 - "Encrypted stored transfers"
Cohesion: 0.29
Nodes (6): Cryptographic format, Download-budget state machine, Encrypted stored transfers, Running a service, User workflow, Why the browser key follows `#`

### Community 151 - "normalizeCodeInput"
Cohesion: 0.33
Nodes (4): normalizeCodeInput(), TestFriendlyTransferError(), TestNormalizeCodeInput(), friendlyTransferError()

### Community 153 - "build"
Cohesion: 0.33
Nodes (6): name, runs-on, strategy, build, fail-fast, matrix

### Community 154 - "include"
Cohesion: 0.33
Nodes (6): artifact, bin, name, os, platform, include

### Community 156 - "Third-Party Notices"
Cohesion: 0.33
Nodes (5): github.com/fxamacker/cbor/v2 v2.9.0, gvisor.dev/gvisor v0.0.0-20260224225140-573d5e7127a8 and go4.org/mem, Tailcat snapshot and tailscale.com v1.102.3, Third-Party Notices, @xterm/xterm v6.0.0 and @xterm/addon-fit v0.11.0

### Community 157 - "historyManager"
Cohesion: 0.33
Nodes (3): historyFile, historyItem, historyManager

### Community 158 - ".prettierrc.json"
Cohesion: 0.40
Nodes (4): printWidth, semi, singleQuote, trailingComma

### Community 159 - "on"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, tags

### Community 164 - "Testing"
Cohesion: 0.50
Nodes (3): Local Reconnect Interruptions, Testing, Transfer Update Checks

### Community 174 - "Browser E2E tests"
Cohesion: 0.50
Nodes (3): Browser E2E tests, Layout, Run

### Community 201 - "summarize/main.go"
Cohesion: 0.20
Nodes (14): fail(), literatureRows(), main(), num(), parseTable(), relayRuns(), TestLiteratureRows(), TestLiteratureRowsEmptyCSV() (+6 more)

### Community 205 - "scripts"
Cohesion: 0.20
Nodes (10): scripts, build, build:dev, dev, format, format:check, lint, preview (+2 more)

### Community 208 - "croc.go"
Cohesion: 0.06
Nodes (22): blockingCLIReader, Commands, installManifest, proxyContextKey, Chunk, benchProgress, compressionSummary, overwritePayload (+14 more)

### Community 211 - "rootLock"
Cohesion: 0.47
Nodes (4): rootLock, acquireRootLock(), errorsNewStoreLocked(), acquireRootLock()

### Community 213 - ".ServeHTTP"
Cohesion: 0.67
Nodes (3): requestsCurlInstaller(), requestsInstaller(), requestsWgetInstaller()

## Knowledge Gaps
- **8 isolated node(s):** `$zero`, `CodecStored`, `CodecHuffman`, `CodecS2`, `CodecZstd` (+3 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 804 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **50 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Client` connect `Client` to `stop`, `os.File`, `sync.Mutex`, `tailcatDataTransport`, `transferAttemptState`, `.sendData`, `Send`, `Comm`, `net.Conn`, `Root`, `pakekey.go`, `Output`, `crypt.go`, `proxy.go`, `newClient`, `croc.go`, `Codec`, `transferManager`, `EncodeChunk`, `time.Duration`, `.updateState`, `FileInfo`, `.processMessage`, `tailcatDataListener`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._
- **What connects `$zero`, `CodecStored`, `CodecHuffman` to the rest of the system?**
  _8 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `monitor.ts` be split into smaller, more focused modules?**
  _Cohesion score 0.12903225806451613 - nodes in this community are weakly interconnected._
- **Why does `transferManager` connect `transferManager` to `monitorReport`, `App`, `logManager`, `sync.Mutex`, `Client`, `transferAttemptState`, `time.Time`, `NewApp`, `croc.go`, `runStore`, `storeclient/client.go`, `historyManager`, `runBenchVariant`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.021917808219178082 - nodes in this community are weakly interconnected._
- **Should `os.File` be split into smaller, more focused modules?**
  _Cohesion score 0.12105263157894737 - nodes in this community are weakly interconnected._
- **Should `croc_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08417508417508418 - nodes in this community are weakly interconnected._