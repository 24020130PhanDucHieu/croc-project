# Graph Report - croc-desktop  (2026-12-05)

## Corpus Check
- 436 files · ~315,259 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 61 file(s) not represented in the graph (top: .csv 34, (none) 11, .woff2 6)

## Summary
- 4669 nodes · 16156 edges · 213 communities (165 shown, 48 thin omitted)
- Extraction: 91% EXTRACTED · 9% INFERRED · 0% AMBIGUOUS · INFERRED: 1512 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `d9c0d1bb`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- monitor.ts
- service_test.go
- testing.T
- RunsPanel.tsx
- tailnet_test.go
- Run
- runexport.go
- RelayIndex
- autotech_link_test.go
- sync.Mutex
- croc_test.go
- Client
- unzipDirectoryFromReaderWithLimit
- transferAttemptState
- service.go
- Relays
- api.ts
- runStore
- send
- .sendData
- emitChunkedSenderInfo
- handleMultiError
- recordedBenchmarks
- run/main.go
- time.Time
- .AttachLocalTerminal
- Host
- tailcat.go
- storeclient/client.go
- .connectRelayControlContext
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
- io.Reader
- newTestApp
- clientDeps
- pakekey.go
- io.Writer
- flag.go
- updateCommand
- service.go
- vars
- wails.d.ts
- compression.ts
- steps
- golang.org/x/crypto/ssh.Signer
- Output
- crypt.go
- .startDownload
- bigFile
- autotech_sample_test.go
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
- WithCtx
- App
- utils_test.go
- flag.FlagSet
- FileRow.tsx
- sim.go
- newClient
- HashFileCtx
- compress/models.ts
- NewProgress
- newApp
- useT
- unzipDirectoryFromReaderWithLimit
- Server
- Codec
- controller_test.go
- transferManager
- newRunStore
- compress_test.go
- oraclecli/main.go
- oracle/clock_windows.go
- .updateState
- gen.go
- StringSliceFlag
- ChunkRef
- server
- compilerOptions
- .golangci.yml
- args
- BenchmarkView.tsx
- buildCrocOptions
- Design — croc GUI
- .RunContext
- updateCommand
- SendView.tsx
- stop
- socks5_test.go
- ConnBlob
- .Receive
- App.tsx
- install.sh
- publish-release
- with
- options.go
- FileInfo
- startTerminal
- Client
- adaptiveTransfer
- controllerFacts
- croc v11 desktop migration
- .processMessage
- tailnet_app_test.go
- croc-desktop/models.ts
- steps
- Comm
- message_test.go
- Summarize
- fakeTailcatTransport
- tailnetManager
- install.ps1
- HashFile
- productionTailcatDataTransport
- commandCategory
- Parse
- techniquePreset
- logManager
- tailcatDataBundle
- updateversion_test.go
- mnemonicode_test.go
- croc-desktop/index.ts
- croc/models.ts
- NewApp
- manifestTestClient
- renderCommands
- RelayCapabilitySet
- Share
- publish-homebrew
- newDefaultServer
- SSH terminal sharing
- Encrypted stored transfers
- normalizeCodeInput
- revokeStored
- build
- include
- .recordRun
- Third-Party Notices
- historyManager
- .prettierrc.json
- on
- chunkStats
- transferLifecycle
- TestZipDirectoryHonoursExclusions
- Testing
- ErrorFormatter
- errRequiredFlags
- sync/atomic.Int64
- pakeHandshakeError
- tailcatProtocolError
- transferDisconnectError
- run.sh
- copyStdinContext
- MarkFileForRemoval
- Browser E2E tests
- .ListenPrepared
- compressionSummary
- historyItem
- sanitizedError
- relayAdmissionError
- recordedBenchmarks
- croc-desktop
- cli/README.md
- wordlists/README.md
- prepare-sources-tarball.sh
- upload-src-tarball.sh
- summarize/main.go
- tailnetState
- techniqueAdvice
- scripts
- formatSSHBrowserLinks
- resolveUnzipPath
- croc.go
- raw.d.ts
- HTTPError
- rootLock
- net/http.Request

## God Nodes (most connected - your core abstractions)
1. `Client` - 96 edges
2. `App` - 81 edges
3. `useT()` - 81 edges
4. `Comm` - 70 edges
5. `Service` - 51 edges
6. `t()` - 50 edges
7. `Host` - 48 edges
8. `NewApp()` - 46 edges
9. `transferAttemptState` - 43 edges
10. `New()` - 39 edges

## Surprising Connections (you probably didn't know these)
- `Layout` --references--> `relay()`  [INFERRED]
  e2e/README.md → third_party/croc/src/cli/cli.go
- `Protocol and trust model` --references--> `relay()`  [INFERRED]
  third_party/croc/src/docs/SSH_SHARING.md → third_party/croc/src/cli/cli.go
- `Pinned croc engine` --references--> `Hooks`  [INFERRED]
  third_party/croc/UPSTREAM.md → third_party/croc/src/croc/hooks.go
- `writeEvalFiles()` --calls--> `Summarize()`  [EXTRACTED]
  autoeval_test.go → bench/autoeval/stats.go
- `fallbackAdvice()` --calls--> `DefaultTechnique()`  [EXTRACTED]
  autotech.go → third_party/croc/src/croc/technique.go

## Import Cycles
- None detected.

## Communities (213 total, 48 thin omitted)

### Community 0 - "monitor.ts"
Cohesion: 0.12
Nodes (26): ConnStats, Decision, Explanation, MonitorEvent, SecurityInfo, Stage, Bars(), ChunkInspector() (+18 more)

### Community 1 - "service_test.go"
Cohesion: 0.17
Nodes (32): Config, storedFixture, testClock, New(), claimTransfer(), commitTransfer(), createFixture(), createFixtureDownloads() (+24 more)

### Community 2 - "testing.T"
Cohesion: 0.03
Nodes (123): startSink(), TestProxyLimitsWireRate(), benchTempDirs(), TestCancelBenchmarkLeavesNoTempDir(), TestWireFieldNames(), formatShellAssignment(), formatSSHJoinCommand(), formatUnixSSHCodeMessage() (+115 more)

### Community 3 - "RunsPanel.tsx"
Cohesion: 0.18
Nodes (19): RunRecord, COLUMNS, Kpi(), RunsPanel(), RunsPanelProps, formatWhen(), BASELINE, filterRuns() (+11 more)

### Community 4 - "tailnet_test.go"
Cohesion: 0.13
Nodes (21): captureLog, chanListener, fakeNode, newTailnetManager(), newFakeNode(), newTestManager(), TestConnectErrorIsReadableAndHidesKey(), TestConnectGoesOnline() (+13 more)

### Community 5 - "Run"
Cohesion: 0.25
Nodes (9): Config, WindowSize, HandshakeError(), normalizeWindowSize(), Run(), sshHandshakeError(), watchWindowChanges(), watchWindowChanges() (+1 more)

### Community 6 - "runexport.go"
Cohesion: 0.31
Nodes (15): reportMeta, barChart(), csvSafe(), esc(), groupKey(), mixChart(), onOff(), runLabel() (+7 more)

### Community 7 - "RelayIndex"
Cohesion: 0.22
Nodes (9): GenerateForRelay(), generateForRelay(), RelayIndex(), TestGenerateForRelayUsesNormalCodes(), TestGenerateForRelayValidatesAndPropagatesErrors(), TestRelayIndexRejectsInvalidCount(), TestRelayIndexVectors(), relayForCode() (+1 more)

### Community 8 - "autotech_link_test.go"
Cohesion: 0.14
Nodes (20): fallbackAdvice(), estimateLink(), fileExt(), historyPrefers(), relayKey(), sizeBucket(), near(), run() (+12 more)

### Community 9 - "sync.Mutex"
Cohesion: 0.14
Nodes (6): benchState, testBuffer, brokerReader, inputBroker, lockedBuffer, sshTestClient

### Community 10 - "croc_test.go"
Cohesion: 0.07
Nodes (69): testRelay, Debug(), GetFilesInfo(), GetFilesInfoContext(), cancelClients(), cancelWhenTransferReady(), createTestFile(), freeConsecutiveTestPorts() (+61 more)

### Community 11 - "Client"
Cohesion: 0.10
Nodes (8): receiveStats, TestChunkFitsDeclaredFileSize(), chunkFits(), generateReconnectRoom(), Client, isFatalSenderRouteError(), normalizeRelayAddress(), webReceiveURL()

### Community 12 - "unzipDirectoryFromReaderWithLimit"
Cohesion: 0.29
Nodes (6): copyWithExtractedSizeLimit(), RejectSymlinkPath(), TestCopyWithExtractedSizeLimitDoesNotWritePastLimit(), UnzipDirectoryContext(), unzipDirectoryFromReaderWithLimit(), UnzipDirectoryWithLimitContext()

### Community 13 - "transferAttemptState"
Cohesion: 0.11
Nodes (6): tailcatDataListener, tailcatListenResult, transferAttemptState, relayRampIndices(), stagedRelayIndices(), validateTailcatBundle()

### Community 14 - "service.go"
Cohesion: 0.18
Nodes (8): createRequest, creationWindow, fileHasSize(), PublicConfig, minTime(), writeAtomic(), writeJSONAtomic(), runtimeConfig

### Community 15 - "Relays"
Cohesion: 0.15
Nodes (22): clearBestPublicRelay(), clearBestPublicRelayOnSendError(), getBestRelayCacheFile(), loadBestPublicRelay(), saveBestPublicRelay(), selectBestPublicRelay(), selectPublicRelay(), TestBestPublicRelayCacheUsesAddressAndCurrentPoolOrder() (+14 more)

### Community 16 - "api.ts"
Cohesion: 0.07
Nodes (40): App, AppStrict, CandidateState, CompressionSummary, ControllerConfig, ControllerFacts, FileEntry, FULL_TECH (+32 more)

### Community 17 - "runStore"
Cohesion: 0.25
Nodes (5): runRecord, runStore, seriesPoint, runFileLabel(), baseName()

### Community 18 - "send"
Cohesion: 0.08
Nodes (36): historyPath(), logPath(), runsPath(), tailnetDir(), assignPublicRelay(), assignPublicRelayForCode(), determinePass(), getClassicConfigFile() (+28 more)

### Community 19 - ".sendData"
Cohesion: 0.23
Nodes (6): requestedChunkQueue, newRequestedChunkQueue(), TestRequestedChunkQueueCompletesEmptyRequest(), TestRequestedChunkQueueHonorsResumeRanges(), TestRequestedChunkQueueLateWorkersClaimExactlyOnce(), ChunkRangesToChunks()

### Community 20 - "emitChunkedSenderInfo"
Cohesion: 0.12
Nodes (16): fileInfoManifestHeader, fileInfoManifestLimits, incomingFileManifest, SenderInfo, emitChunkedSenderInfo(), encodeFileInfoBatches(), fileInfoForWire(), fileInfoManifestHeaderFromSenderInfo() (+8 more)

### Community 21 - "handleMultiError"
Cohesion: 0.22
Nodes (6): exitError, MultiError, multiError, HandleExitCoder(), handleMultiError(), newMultiError()

### Community 22 - "recordedBenchmarks"
Cohesion: 0.40
Nodes (4): recordedBenchmarks, recordedFinalRow, recordedLitRow, recordedRelayRow

### Community 23 - "run/main.go"
Cohesion: 0.22
Nodes (13): TestCPUSecondsNilIsZero(), TestCPUSecondsOfBusyChild(), check(), cpuSeconds(), datasetSize(), fileHash(), main(), parseMix() (+5 more)

### Community 24 - "time.Time"
Cohesion: 0.10
Nodes (11): startupTiming, blockingSSHServer, claimResponse, completeResponse, createResponse, claimResponse, completeResponse, createResponse (+3 more)

### Community 25 - ".AttachLocalTerminal"
Cohesion: 0.36
Nodes (5): detachReader, TestDetachReaderImmediate(), TestDetachReaderImmediateControlC(), TestDetachReaderStopsAtControlBracket(), TestDetachReaderStopsHostAtControlC()

### Community 26 - "Host"
Cohesion: 0.07
Nodes (22): Host, HostConfig, hostDeps, HostEvent, hostTransport, invitation, JoinEvent, JoinState (+14 more)

### Community 27 - "tailcat.go"
Cohesion: 0.05
Nodes (15): closeWriter, DERPMapCache, DERPMapURL, expandForServer, memDERPMapCache, memDERPMapEntry, PrivateKey, PickBestRegion() (+7 more)

### Community 28 - "storeclient/client.go"
Cohesion: 0.15
Nodes (25): Client, createRequest, downloadSession, preparedUpload, Progress, uploadFile, UploadOptions, UploadResult (+17 more)

### Community 29 - ".connectRelayControlContext"
Cohesion: 0.28
Nodes (4): peerDiscoveryResult, receiverRelayAttempt, relayControlResult, discoveredRelayAddresses()

### Community 30 - "lookup"
Cohesion: 0.20
Nodes (10): localLookupIP(), localLookupIPContext(), lookup(), remoteLookupIP(), remoteLookupIPContext(), ResolveRelayAddress(), TestLocalLookupIP(), TestLookupFunction() (+2 more)

### Community 31 - "Command"
Cohesion: 0.07
Nodes (21): ActionFunc, AfterFunc, Author, BashCompleteFunc, BeforeFunc, Command, CommandCategories, commandCategories (+13 more)

### Community 32 - "README.md"
Cohesion: 0.06
Nodes (32): 1. Correction, 2. Warning, 3. Temporary Ban, 4. Permanent Ban, Attribution, Contributor Covenant Code of Conduct, Enforcement, Enforcement Guidelines (+24 more)

### Community 33 - "net.Conn"
Cohesion: 0.07
Nodes (34): dialResult, pathTracker, Prepared, sessionIdentities, sharedOwner, firstFrameObserver, closeConnections(), Bundle (+26 more)

### Community 34 - "webrelay_test.go"
Cohesion: 0.05
Nodes (44): modifyOptionsForPlatform(), modifyOptionsForPlatform(), modifyOptionsForPlatform(), isMobileGOOS(), main(), umamiEvent, UmamiReporter, NewUmamiReporter() (+36 more)

### Community 35 - ".prepareFishFlags"
Cohesion: 0.31
Nodes (3): escapeSingleQuotes(), fishAddFileFlag(), prefixedValues()

### Community 36 - "Root"
Cohesion: 0.17
Nodes (6): Normalize(), Root, native(), splitPath(), UnzipDirectoryFromFileAtRootWithLimit(), UnzipDirectoryFromFileAtRootWithLimitContext()

### Community 37 - "DiskUsage"
Cohesion: 0.09
Nodes (10): DiskUsage, NewDiskUsage(), NewDiskUsage(), NewDiskUsage(), statFSAvailableBytes(), statFSFreeBytes(), statFSSizeBytes(), statFSAvailableBytes() (+2 more)

### Community 38 - "DurationFlag"
Cohesion: 0.06
Nodes (6): BoolFlag, DurationFlag, IntFlag, StringFlag, flagFromEnvOrFile(), flagNames()

### Community 39 - "locoBackend"
Cohesion: 0.10
Nodes (17): locoBackend, AddrForNodeKey(), EncodeMeowed(), EncodeMeowPing(), IsMeowedPacket(), IsMeowPacket(), ParseMeowPing(), createEngine() (+9 more)

### Community 40 - "frontend/package.json"
Cohesion: 0.08
Nodes (31): dependencies, react@^18.3.1, react-dom@^18.3.1, @wailsio/runtime@^3.0.0-alpha2.117, devDependencies, eslint@^10.7.0, @eslint/js@^10.0.1, eslint-plugin-react-hooks@^7.1.1 (+23 more)

### Community 41 - "io.Reader"
Cohesion: 0.15
Nodes (19): Cell, key, Report, writeEvalFiles(), load(), main(), Markdown(), Merge() (+11 more)

### Community 42 - "newTestApp"
Cohesion: 0.10
Nodes (29): TestFolderTransfer(), TestHistoryAndLogsClear(), newTestApp(), newTestAppDefault(), newTestAppWithLocal(), TestDeclineTransfer(), TestFileTransfer(), TestTextTransfer() (+21 more)

### Community 43 - "clientDeps"
Cohesion: 0.11
Nodes (27): authorization, ClientConfig, clientDeps, clientSessionConfig, joinAttemptResult, joinClient, sshOffer, TransportMode (+19 more)

### Community 44 - "pakekey.go"
Cohesion: 0.18
Nodes (14): Context, TestChunkedFileInfoCapabilityNegotiatesThroughPAKE(), Confirm(), confirmationTag(), Derive(), frame(), Keys, Identities() (+6 more)

### Community 45 - "io.Writer"
Cohesion: 0.09
Nodes (14): completionColorWriter, loggerWriter, printHelp(), TestWriteTailcatRelayFallbackWarning(), writeTailcatRelayFallbackWarning(), decompress(), init(), clearReceiveStatus() (+6 more)

### Community 46 - "flag.go"
Cohesion: 0.11
Nodes (17): DocGenerationFlag, RequiredFlag, Serializer, flagStringSliceField(), flagValue(), formatDefault(), Flag, hasFlag() (+9 more)

### Community 47 - "updateCommand"
Cohesion: 0.13
Nodes (24): updateRoundTripper, applyStandaloneUpdate(), applyStandaloneUpdateWithAssetName(), downloadUpdate(), executableInvocationUsesSymlink(), extractUpdateBinary(), installManifestPath(), newUpdateHTTPClient() (+16 more)

### Community 48 - "service.go"
Cohesion: 0.21
Nodes (10): metadata, state, bearer(), capabilityMatches(), Service, isTombstone(), readMetadata(), validID() (+2 more)

### Community 49 - "vars"
Cohesion: 0.07
Nodes (33): cmds, summary, task, vars, cmds, summary, includes, android (+25 more)

### Community 51 - "compression.ts"
Cohesion: 0.08
Nodes (46): AcceptPayload, DonePayload, OverwritePayload, ProgressPayload, TransferStateName, CodecBar(), codecColor(), useCodecLabel() (+38 more)

### Community 52 - "steps"
Cohesion: 0.09
Nodes (30): name, runs-on, steps, CROC_TEST_CLI, GOBIN, name, runs-on, steps (+22 more)

### Community 53 - "golang.org/x/crypto/ssh.Signer"
Cohesion: 0.33
Nodes (6): testServerEvents, serveTestSSH(), startTestSSH(), TestRunPinnedInteractiveSession(), testSigner(), generateHostSigner()

### Community 54 - "Output"
Cohesion: 0.12
Nodes (23): formatStoredSendInstructions(), receiveStored(), sendStored(), storedCallbacks(), styleStoredStatus(), askReceiveOverwrite(), CopyToClipboard(), copyToClipboard() (+15 more)

### Community 55 - "crypt.go"
Cohesion: 0.16
Nodes (23): Decrypt(), DecryptAEAD(), DecryptAEADInPlace(), DecryptChaCha(), Encrypt(), EncryptAEAD(), EncryptAEADTo(), EncryptChaCha() (+15 more)

### Community 56 - ".startDownload"
Cohesion: 0.12
Nodes (27): downloadState, roundTripFunc, OpenRoot(), TestRootAtomicWriteAndRename(), TestRootConcurrentFilesystemMutationCannotEscape(), TestRootRenameReplacesFinalSymlinkNotTarget(), TestRootWriteResistsParentReplacement(), readDownloadState() (+19 more)

### Community 57 - "bigFile"
Cohesion: 0.13
Nodes (21): clearUnfinishedProgress(), HighwayHashFile(), IMOHashFile(), IMOHashFileFull(), MD5HashFile(), newFileProgress(), BenchmarkHighwayHash(), BenchmarkImoHash() (+13 more)

### Community 58 - "autotech_sample_test.go"
Cohesion: 0.19
Nodes (20): measureCodec(), sampleData(), randBytes(), TestSampleCompressibleText(), TestSampleDeadlineTruncates(), TestSampleEmptyAndMissing(), TestSampleFolderIsCapped(), TestSampleLooksPastTheHead() (+12 more)

### Community 59 - "Context"
Cohesion: 0.10
Nodes (14): Context, lookupFlag(), lookupFlagSet(), makeFlagNameVisitor(), lookupBool(), lookupInt(), lookupString(), setDebugLevel() (+6 more)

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
Cohesion: 0.13
Nodes (17): envOr(), parseFloats(), skipped(), TestAutoEval(), inDir(), runBenchVariant(), runQuickBenchmark(), sha256File() (+9 more)

### Community 64 - "app.ts"
Cohesion: 0.04
Nodes (16): $$createType10, $$createType15, $$createType19, $$createType20, $$createType4, $$createType5, $$createType8, GetHistory() (+8 more)

### Community 65 - "terminalHub"
Cohesion: 0.08
Nodes (27): attachment, byteRing, memoryPTY, sharedSSHServer, terminalHub, TestAttachRelaySSHUsesPinnedHostKey(), TestHostCloseWaitsForSessionsAndReturnsStableError(), TestStartHostCleansUpTerminalWhenTransportFails() (+19 more)

### Community 66 - "lan_test.go"
Cohesion: 0.40
Nodes (3): TestLanAddressesAreUsableIPv4(), TestPickLanAddresses(), pickLanAddresses()

### Community 67 - "New"
Cohesion: 0.09
Nodes (33): TestDiscoverReceivePeersTimesOut(), TestReconnectRetryEligibility(), TestSenderWaitsPastAlternateRouteTimeoutAfterRouteIsReady(), newStop(), progressiveTestClient(), progressiveTestFile(), TestDefaultHashUsesXXHashWithProgressivePeer(), TestExactHashDecisionIsConsumed() (+25 more)

### Community 68 - "monitorReport"
Cohesion: 0.06
Nodes (30): CandidateState, chunkStats, fakeSource, monitorEvent, monitorPoller, monitorReport, monitor, appendSeries() (+22 more)

### Community 69 - "tcp_test.go"
Cohesion: 0.21
Nodes (24): WithHandshakeTimeout(), ConnectToTCPServer(), PingServer(), Run(), BenchmarkConnection(), openPartialHandshake(), startConfiguredTestServer(), startTestServer() (+16 more)

### Community 70 - "WithCtx"
Cohesion: 0.18
Nodes (22): TestMain(), TestMain(), freePorts(), startBenchRelays(), startRelays(), TestStartRelaysReportsBusyPort(), waitListening(), cmdRelay() (+14 more)

### Community 71 - "App"
Cohesion: 0.05
Nodes (6): App, AppInfo, protocolFacts, decodeQrText(), parseThrottleMbps(), crocModuleVersion()

### Community 72 - "utils_test.go"
Cohesion: 0.11
Nodes (32): FindOpenPorts(), IsLocalIP(), LocalIP(), createTestZipWithModTime(), createZipWithEntries(), forgeCentralDirectoryUncompressedSize(), intSliceSame(), TestByteCountDecimal() (+24 more)

### Community 73 - "flag.FlagSet"
Cohesion: 0.14
Nodes (8): Args, iterativeParser, copyFlag(), normalizeFlags(), flagSet(), isSplittable(), parseIter(), splitShortOptions()

### Community 74 - "FileRow.tsx"
Cohesion: 0.16
Nodes (20): archiveExts, docExts, FileIconKind, fileIconKind(), FilePreview(), FileRow(), FileTypeIcon(), IconGlyph() (+12 more)

### Community 75 - "sim.go"
Cohesion: 0.14
Nodes (33): TestMoreLanesNeverSlowerThanOneOnFastLink(), TestReplayLanesOneLaneMatchesSerial(), BestFixedLanes(), Fixed(), FixedLanes(), Oracle(), Profile(), Replay() (+25 more)

### Community 76 - "newClient"
Cohesion: 0.10
Nodes (26): TransportMode, applyRememberedSendOptions(), resolveSendTransport(), TestApplyRememberedSendOptionsDisableClipboard(), TestApplyRememberedSendOptionsTransport(), TestTransportRejectsInvalidValuesAndIncompatibleCLIOptions(), TestRelayOnlySendTransportNormalizesRememberedDERP(), TestFeatureAdvertisedOnlyWhenEnabled() (+18 more)

### Community 77 - "HashFileCtx"
Cohesion: 0.14
Nodes (17): HashFileCtx(), HighwayHashReader(), IMOHashReader(), IMOHashReaderFull(), imoHashV2Offsets(), imoHashV2Reader(), MD5HashReader(), NewCtxFile() (+9 more)

### Community 78 - "compress/models.ts"
Cohesion: 0.11
Nodes (14): CandidateState, Codec, CodecHuffman, CodecS2, CodecStored, CodecZstd, CodecZstdBest, $zero (+6 more)

### Community 79 - "NewProgress"
Cohesion: 0.10
Nodes (18): ProgressConfig, displayWidthPrefix(), FitProgressDescription(), NewProgress(), ProgressDescription(), progressDescriptionWidth(), progressTheme(), progressWriter() (+10 more)

### Community 80 - "newApp"
Cohesion: 0.11
Nodes (23): capturedRelayConfig, newApp(), runRelayWithCapturedConfig(), runRelayWithCapturedMaxRooms(), TestRelayAdmissionLimitConfiguration(), TestRelayHandshakeGuardConfiguration(), TestRelayMaxRoomsOpenConfiguration(), TestRelayRejectsNonPositiveAdmissionLimits() (+15 more)

### Community 81 - "useT"
Cohesion: 0.17
Nodes (28): compressionSavingsPct(), formatBytes(), SeriesPoint, ConnectionsPanel(), DecisionLog(), KINDS, ProtocolTimeline(), SecurityPanel() (+20 more)

### Community 82 - "unzipDirectoryFromReaderWithLimit"
Cohesion: 0.12
Nodes (19): Kind, CollisionKey(), ForbiddenComponent(), Entry, hasWindowsVolume(), isWindowsDeviceName(), BenchmarkValidateEntries200K(), FuzzNormalize() (+11 more)

### Community 83 - "Server"
Cohesion: 0.12
Nodes (11): PingForTest(), WaitForDERPForTest(), Server, tcpipStackOf(), mkLogger(), TestHalfClose(), TestRemoveAllowedClient(), TestTailcat() (+3 more)

### Community 84 - "Codec"
Cohesion: 0.16
Nodes (3): codecStat, Controller, Stats

### Community 85 - "controller_test.go"
Cohesion: 0.10
Nodes (42): controllerFacts, DefaultConfig(), Config, NewController(), altRun(), obs(), primed(), TestAlternatingBlocksStayNearOracle() (+34 more)

### Community 86 - "transferManager"
Cohesion: 0.08
Nodes (10): AcceptRequest, acceptPayload, fileEntry, transferManager, TestBuildHistoryItem(), TestBuildHistoryItemFileCap(), notify(), Hooks (+2 more)

### Community 87 - "newRunStore"
Cohesion: 0.16
Nodes (17): exportRuns(), TestExportRunsWritesFiles(), TestReportSurvivesEmptyCodecMixAndNoWire(), TestRunsCSVIsExcelSafe(), TestRunsReportHTML(), TestTwoExportsInOneSecondDoNotCollide(), newRunStore(), rec() (+9 more)

### Community 88 - "compress_test.go"
Cohesion: 0.13
Nodes (25): resettableReadCloser, BenchmarkFrameWrite(), benchmarkFrameWriter(), Compress(), compress(), CompressTo(), CompressWithOption(), Decompress() (+17 more)

### Community 89 - "oraclecli/main.go"
Cohesion: 0.09
Nodes (33): readSpread(), weightedRatio(), entropy(), main(), main(), TestProfileMeasuresShortEncodes(), TestProfileWireSizesMatchEncoder(), fatal() (+25 more)

### Community 90 - "oracle/clock_windows.go"
Cohesion: 0.40
Nodes (4): elapsed(), tick(), elapsed(), tick()

### Community 91 - ".updateState"
Cohesion: 0.13
Nodes (13): formatDescription(), normalizeReceiveFilePath(), normalizeReceiveFolder(), validateReceiveMetadata(), validateReceiveSymlinkTarget(), TestNormalizeReceiveFolderAllowsSSHSubstrings(), TestNormalizeReceiveFolderRejectsCaseFoldedSensitiveComponents(), allZero() (+5 more)

### Community 92 - "gen.go"
Cohesion: 0.17
Nodes (18): Generate(), Kind, deflateRatio(), TestAltBlocksAlternate(), TestAltSmallerThanOneBlock(), TestGenerateSizes(), TestKindsHaveExpectedCompressibility(), TestZipStoredIsValidZip() (+10 more)

### Community 93 - "StringSliceFlag"
Cohesion: 0.12
Nodes (4): StringSlice, StringSliceFlag, lookupStringSlice(), NewStringSlice()

### Community 94 - "ChunkRef"
Cohesion: 0.16
Nodes (27): ChunkCipher, manifestSize(), aeadFor(), chunkAAD(), ChunkRefs(), decodeManifest(), derive(), GenerateTransferID() (+19 more)

### Community 95 - "server"
Cohesion: 0.16
Nodes (12): fastAdmissionRequest, handshakeResult, roomInfo, roomMap, server, canonicalSource(), newAdmissionLimiter(), TestAdmissionLimiterEnforcesSourceAndRoomWindows() (+4 more)

### Community 96 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, isolatedModules, jsx, lib, module, moduleResolution, noEmit, noFallthroughCasesInSwitch (+8 more)

### Community 97 - ".golangci.yml"
Cohesion: 0.13
Nodes (16): generated, paths, rules, formatters, enable, exclusions, linters, default (+8 more)

### Community 99 - "BenchmarkView.tsx"
Cohesion: 0.10
Nodes (28): BenchProgress, BenchResult, HistoryItem, RecordedFinalRow, compareRun(), DATASET_ORDER, finalSpeedups(), groupByKind() (+20 more)

### Community 100 - "buildCrocOptions"
Cohesion: 0.12
Nodes (16): SavedCode, Settings, TestDesktopKeepsRelayAndLANTransport(), buildCrocOptions(), defaultSettings(), loadSettings(), saveSettings(), settingsFile() (+8 more)

### Community 101 - "Design — croc GUI"
Cohesion: 0.11
Nodes (17): Compression evidence components (2026-12-03), CTA voice, Design — croc GUI, Exports, Genre, Logo, Macrostructure family, Microinteractions stance (+9 more)

### Community 102 - ".RunContext"
Cohesion: 0.12
Nodes (27): helpPrinter, helpPrinterCustom, requiredFlagsErr, HandleAction(), checkRequiredFlags(), NewContext(), checkCommandCompletions(), checkCommandHelp() (+19 more)

### Community 103 - "updateCommand"
Cohesion: 0.10
Nodes (34): releaseVersion, roundTripFunc, transferVersionChecker, versionCheckCache, versionCheckHandle, versionCheckResult, compileTime(), NewApp() (+26 more)

### Community 104 - "SendView.tsx"
Cohesion: 0.10
Nodes (30): ChunkRecord, CompareResult, onEvent(), Technique, TechniqueAdvice, TechniquePreset, createAdviceLoader(), nextAuto() (+22 more)

### Community 106 - "socks5_test.go"
Cohesion: 0.24
Nodes (13): dialFunc, isTailnetAddr(), pipe(), serveSocks5(), startSocks5(), socks5Connect(), TestIsTailnetAddr(), TestSocks5ConnectRelaysBytes() (+5 more)

### Community 107 - "ConnBlob"
Cohesion: 0.14
Nodes (13): ConnBlob, ConnInfo, NodePublic, wireConnInfo, wireNode, wireRegion, NewClient(), ParseConnBlob() (+5 more)

### Community 108 - ".Receive"
Cohesion: 0.20
Nodes (6): decryptLocalProbePayload(), encryptLocalProbePayload(), isTransferDisconnectError(), receiveControlFrame(), TestLocalIPExchangeRequiresAuthenticatedEncryption(), Warning()

### Community 109 - "App.tsx"
Cohesion: 0.06
Nodes (47): AppInfo, copyToClipboard(), LogEntry, Settings, App(), Tab, TabIcon(), tabs (+39 more)

### Community 110 - "install.sh"
Cohesion: 0.41
Nodes (12): curl_gh(), detect_platform(), download_asset(), error(), get_latest_version(), info(), install_linux_appimage(), install_macos_dmg() (+4 more)

### Community 111 - "publish-release"
Cohesion: 0.17
Nodes (12): env, APP_VERSION, jobs, publish-release, name, permissions, contents, if (+4 more)

### Community 112 - "with"
Cohesion: 0.15
Nodes (13): with, body, cache, cache-dependency-path, fail_on_unmatched_files, fetch-depth, files, generate_release_notes (+5 more)

### Community 113 - "options.go"
Cohesion: 0.23
Nodes (15): RoomProtocol, serverOptsFunc, parseRelayPorts(), relay(), TestParseRelayPorts(), TestRelayAdmissionLimitsAreEnforcedOnTheWire(), TestWithAdmissionLimits(), containsSlice() (+7 more)

### Community 114 - "FileInfo"
Cohesion: 0.08
Nodes (19): FileInfo, fileInfoManifestBatch, filePreparationScratch, exactPathExcluded(), GetFilesInfoWithExactExclusions(), GetFilesInfoWithExactExclusionsContext(), gitWalk(), isChild() (+11 more)

### Community 115 - "startTerminal"
Cohesion: 0.26
Nodes (7): terminalProcess, fmtError(), loginShell(), newTerminalProcess(), signalProcessGroup(), startTerminal(), terminalCommand()

### Community 116 - "Client"
Cohesion: 0.22
Nodes (3): Client, PingResult, pathFromStatus()

### Community 117 - "adaptiveTransfer"
Cohesion: 0.07
Nodes (49): cheapSet(), className(), decideTechnique(), secondsPerMB(), setCosts(), TestDecideEchoesLinkAndNeverPicksPipeline(), TestDecideInvalidLinkCountsAsUnknown(), TestDecideInvalidMeasurementFallsBackToDefaults() (+41 more)

### Community 119 - "croc v11 desktop migration"
Cohesion: 0.17
Nodes (10): croc v11 desktop migration, Final review, Implementation and verification, User-visible changes, Verification results (2026-09-27), TestProxySettingsBelongToTransfer(), withProxySettings(), WithProxy() (+2 more)

### Community 120 - ".processMessage"
Cohesion: 0.09
Nodes (21): isEmptyFolder(), validateSendingTextOffer(), stageForMessage(), receiveHashAlgorithm(), TestReceiveHashAlgorithmAllowlist(), formatTransferDirection(), isPublicIP(), peerIP() (+13 more)

### Community 121 - "tailnet_app_test.go"
Cohesion: 0.27
Nodes (10): proxyFor(), newTailnetTestApp(), TestConnectAfterRelayStartedForwards(), TestProxyForKeepsUserProxy(), TestProxyForTailnetRelay(), TestShutdownDisconnectsTailnet(), TestStartRelayAlsoForwardsOnTailnet(), TestTailnetConnectIsLoggedWithoutKey() (+2 more)

### Community 122 - "croc-desktop/models.ts"
Cohesion: 0.04
Nodes (28): GetLastTechnique(), GetRecordedBenchmarks(), GetSettings(), $$createType1, $$createType10, $$createType12, $$createType14, $$createType16 (+20 more)

### Community 123 - "steps"
Cohesion: 0.27
Nodes (11): steps, EXTRA_TAGS, GH_TOKEN, steps, steps, env, if, name (+3 more)

### Community 124 - "Comm"
Cohesion: 0.05
Nodes (68): proxySettings, rawRelayDialResult, authorizationRequest, testError, Transport, unsupportedSSHProtocolError, SSHComponents, ParseSSH() (+60 more)

### Community 125 - "message_test.go"
Cohesion: 0.12
Nodes (21): encryptedManifestRoundTrip(), TestNegotiatedTailcatSenderSelectsAndInstallsEveryStream(), TestTailcatOfferMustBeEncrypted(), Decode(), DecodeWithLimit(), Encode(), encodeWithLimit(), Message (+13 more)

### Community 126 - "Summarize"
Cohesion: 0.45
Nodes (10): median(), Summarize(), join(), runs(), TestMedian(), TestSummarizeAutoMatchesBest(), TestSummarizeAutoMissingMeasurementIsAViolation(), TestSummarizeFlagsAutoSlowerThanBest() (+2 more)

### Community 127 - "fakeTailcatTransport"
Cohesion: 0.20
Nodes (3): fakeTailcatTransport, preparingTailcatTransport, TestRelayOnlyTransportIsUnavailable()

### Community 128 - "tailnetManager"
Cohesion: 0.07
Nodes (12): tailnetFactory, tailnetManager, tailnetNode, tailnetState, tsnetNode, cleanHostname(), newTsnetNode(), redact() (+4 more)

### Community 129 - "install.ps1"
Cohesion: 0.56
Nodes (9): Download-Msi(), Get-AssetName(), Get-GhHeaders(), Get-LatestVersion(), Install-Msi(), Main(), Write-Err(), Write-Info() (+1 more)

### Community 130 - "HashFile"
Cohesion: 0.20
Nodes (11): HashFile(), SHA256(), shouldShowHashProgress(), benchmarkHashFile(), BenchmarkImoHashV2(), BenchmarkSha256(), BenchmarkXXHash(), TestHashFile() (+3 more)

### Community 132 - "productionTailcatDataTransport"
Cohesion: 0.20
Nodes (4): productionTailcatDataTransport, tailcatBuildConfig(), tailcatBuildConfig(), Config

### Community 133 - "commandCategory"
Cohesion: 0.22
Nodes (3): CommandsByName, FlagsByName, lexicographicLess()

### Community 134 - "Parse"
Cohesion: 0.11
Nodes (27): Components, Format, effWordSequence(), Generate(), generate(), GenerateSSH(), generateWords(), isLowercaseListWord() (+19 more)

### Community 136 - "logManager"
Cohesion: 0.09
Nodes (9): waitForPort(), logEntry, logManager, relayManager, relayState, newRelayManager(), TestRelayPasswordDefault(), TestRelayStartStop() (+1 more)

### Community 137 - "tailcatDataBundle"
Cohesion: 0.08
Nodes (13): fakeTailcatListener, productionTailcatListener, tailcatAttemptState, tailcatClientState, tailcatDataBundle, tailcatDataTransport, tailcatDialResult, unavailableTestDataTransport (+5 more)

### Community 138 - "updateversion_test.go"
Cohesion: 0.33
Nodes (8): main(), normalizeVersion(), run(), stampVersion(), assertFileContents(), TestNormalizeVersion(), TestStampVersion(), TestStampVersionRejectsUnexpectedFiles()

### Community 139 - "mnemonicode_test.go"
Cohesion: 0.39
Nodes (7): EncodeWordList(), TestEncodeWordList(), TestEncodeWordListBoundaryValues(), TestEncodeWordListCapacityHandling(), TestEncodeWordListConsistency(), TestWordsRequired(), WordsRequired()

### Community 140 - "croc-desktop/index.ts"
Cohesion: 0.20
Nodes (3): AppInfo, SavedCode, Settings

### Community 141 - "croc/models.ts"
Cohesion: 0.19
Nodes (4): ConnStats, SecurityInfo, Stage, Technique

### Community 142 - "NewApp"
Cohesion: 0.05
Nodes (52): TestEmitWiringDeliversEvents(), TestGetDefaultDownloadDir(), TestGetFileDataURLTooLarge(), TestGetQrPng(), TestIsTransferRunningAndConcurrentSend(), TestNormalizeCodeViaApp(), TestPathsIsDir(), TestSaveSettingsInvalidThrottle() (+44 more)

### Community 143 - "manifestTestClient"
Cohesion: 0.27
Nodes (9): assertManifestCleared(), manifestTestBatch(), manifestTestClient(), manifestTestHeader(), TestChunkedFileInfoEmptyManifest(), TestChunkedFileInfoRejectsInvalidSequencesAndLimits(), TestChunkedFileInfoRoundTripFinalizesOnce(), TestNegotiatedReceiverRejectsLegacyFileInfo() (+1 more)

### Community 144 - "renderCommands"
Cohesion: 0.36
Nodes (8): helpRow, printHelpCustom(), renderAppHelp(), renderCommandHelp(), renderCommands(), renderFlags(), renderHelpRows(), renderSubcommandHelp()

### Community 145 - "RelayCapabilitySet"
Cohesion: 0.28
Nodes (5): RelayCapabilitySet, NewRelayCapabilitySet(), readyCapabilitySet(), TestRelayCapabilityExpiryAndMixedPortRegistration(), TestRelayCapabilityValidationAndOneUseSuffixes()

### Community 146 - "Share"
Cohesion: 0.50
Nodes (6): Share, isLoopbackHost(), normalizeOrigin(), ParseShare(), TestShareURLAndTokenRoundTrip(), validateShare()

### Community 147 - "publish-homebrew"
Cohesion: 0.29
Nodes (7): TAP_GITHUB_TOKEN, publish-homebrew, env, if, name, needs, runs-on

### Community 148 - "newDefaultServer"
Cohesion: 0.32
Nodes (7): roomAdmission, newStop(), newDefaultServer(), TestAdmitToRoomEvictsOldestWaitingRoom(), TestAdmitToRoomJoinsAtCapacityAndExcludesFullRooms(), TestConcurrentRoomAdmissionRespectsWaitingRoomLimit(), TestMaxRoomsOpenOption()

### Community 149 - "SSH terminal sharing"
Cohesion: 0.29
Nodes (6): Host and join, Join from a browser, Protocol and trust model, Reconnection, Security properties and limits, SSH terminal sharing

### Community 150 - "Encrypted stored transfers"
Cohesion: 0.29
Nodes (6): Cryptographic format, Download-budget state machine, Encrypted stored transfers, Running a service, User workflow, Why the browser key follows `#`

### Community 151 - "normalizeCodeInput"
Cohesion: 0.33
Nodes (4): normalizeCodeInput(), TestFriendlyTransferError(), TestNormalizeCodeInput(), friendlyTransferError()

### Community 152 - "revokeStored"
Cohesion: 0.52
Nodes (7): storeReceipt, readStoreReceipts(), removeStoreReceipt(), revokeStored(), saveStoreReceipt(), storeReceiptsPath(), writeStoreReceipts()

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

### Community 162 - "TestZipDirectoryHonoursExclusions"
Cohesion: 0.38
Nodes (7): TestZipDirectoryContextRemovesCanceledArchive(), TestZipDirectoryHonoursExclusions(), TestZipDirectoryHonoursIgnoredPaths(), writeFile(), zipMembers(), ZipDirectory(), ZipDirectoryContext()

### Community 164 - "Testing"
Cohesion: 0.50
Nodes (3): Local Reconnect Interruptions, Testing, Transfer Update Checks

### Community 172 - "copyStdinContext"
Cohesion: 0.50
Nodes (4): copyStdinContext(), getStdin(), getStdinContext(), TestCopyStdinContextCancelsAndRemovesTemporaryFile()

### Community 173 - "MarkFileForRemoval"
Cohesion: 0.50
Nodes (4): MarkFileForRemoval(), RemoveMarkedFiles(), TestRemoveMarkedFilesIgnoresTransferredCleanupFile(), TestRemoveMarkedFilesRemovesOnlyLocalMarkedFiles()

### Community 174 - "Browser E2E tests"
Cohesion: 0.50
Nodes (3): Browser E2E tests, Layout, Run

### Community 201 - "summarize/main.go"
Cohesion: 0.22
Nodes (14): fail(), literatureRows(), main(), num(), parseTable(), relayRuns(), TestLiteratureRows(), TestLiteratureRowsEmptyCSV() (+6 more)

### Community 205 - "scripts"
Cohesion: 0.20
Nodes (10): scripts, build, build:dev, dev, format, format:check, lint, preview (+2 more)

### Community 206 - "formatSSHBrowserLinks"
Cohesion: 1.00
Nodes (3): formatSSHBrowserLinks(), sshBrowserURL(), TestFormatSSHBrowserLinks()

### Community 207 - "resolveUnzipPath"
Cohesion: 0.67
Nodes (3): resolveUnzipPath(), TestResolveUnzipPathAllowsLocalEntries(), TestResolveUnzipPathRejectsNonLocalEntries()

### Community 208 - "croc.go"
Cohesion: 0.06
Nodes (35): main(), blockingCLIReader, Commands, ExitCoder, installManifest, failingReader, zeroReader, proxyContextKey (+27 more)

### Community 211 - "rootLock"
Cohesion: 0.47
Nodes (4): rootLock, acquireRootLock(), errorsNewStoreLocked(), acquireRootLock()

### Community 213 - "net/http.Request"
Cohesion: 0.12
Nodes (12): decodeJSON(), methodNotAllowed(), randomCapability(), remainingDownloadsHeader(), sameOriginRequest(), verifier(), writeJSON(), CapabilityVerifier() (+4 more)

## Knowledge Gaps
- **8 isolated node(s):** `$zero`, `CodecStored`, `CodecHuffman`, `CodecS2`, `CodecZstd` (+3 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 830 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **48 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Client` connect `Client` to `tailnetManager`, `tailcatDataBundle`, `sync.Mutex`, `transferAttemptState`, `.sendData`, `emitChunkedSenderInfo`, `time.Time`, `.connectRelayControlContext`, `Root`, `pakekey.go`, `Output`, `crypt.go`, `proxy.go`, `monitorReport`, `sim.go`, `newClient`, `croc.go`, `Codec`, `transferManager`, `oraclecli/main.go`, `.updateState`, `.Receive`, `FileInfo`, `.processMessage`, `Comm`, `message_test.go`, `fakeTailcatTransport`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._
- **What connects `$zero`, `CodecStored`, `CodecHuffman` to the rest of the system?**
  _8 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `monitor.ts` be split into smaller, more focused modules?**
  _Cohesion score 0.12298387096774194 - nodes in this community are weakly interconnected._
- **Why does `App` connect `App` to `tailnetManager`, `lan_test.go`, `buildCrocOptions`, `autotech_link_test.go`, `logManager`, `socks5_test.go`, `sync.Mutex`, `NewApp`, `croc.go`, `controller_test.go`, `recordedBenchmarks`, `normalizeCodeInput`, `transferManager`, `historyManager`, `runBenchVariant`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.02526984126984127 - nodes in this community are weakly interconnected._
- **Why does `StringSliceFlag` connect `StringSliceFlag` to `croc.go`, `flag.go`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `tailnet_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13068181818181818 - nodes in this community are weakly interconnected._