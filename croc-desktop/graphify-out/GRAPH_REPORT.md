# Graph Report - croc-desktop  (2026-12-04)

## Corpus Check
- 401 files · ~368,451 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 58 file(s) not represented in the graph (top: .csv 30, (none) 11, .map 4)

## Summary
- 5396 nodes · 17665 edges · 205 communities (156 shown, 49 thin omitted)
- Extraction: 92% EXTRACTED · 8% INFERRED · 0% AMBIGUOUS · INFERRED: 1412 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Community Hubs (Navigation)
- "node_modules/react-dom/cjs/react-dom.development.js"
- service_test.go
- testing.T
- error
- captureCommitPhaseError
- diffHydratedProperties
- "node_modules/react/cjs/react.development.js"
- mergeLanes
- cli_test.go
- updateDehydratedSuspenseComponent
- croc_test.go
- Client
- utils.go
- transferAttemptState
- time.Time
- Relays
- api.ts
- react-dom_client.js
- .connectRelayControlContext
- commitRootImpl
- Send
- error
- src/cli/cli.go
- run/main.go
- .processExternalIP
- .AttachLocalTerminal
- Host
- tailcat.go
- storeclient/client.go
- time.Time
- updateWorkInProgressHook
- Command
- README.md
- net.Conn
- webrelay_test.go
- "node_modules/react/cjs/react-jsx-dev-runtime.development.js"
- Root
- DiskUsage
- DurationFlag
- locoBackend
- frontend/package.json
- completeWork
- newTestApp
- clientDeps
- pakekey.go
- help.go
- flag.go
- ChildReconciler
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
- throwException
- Context
- helpers.mjs
- Logger
- proxy.go
- runBenchVariant
- app.ts
- terminalHub
- go_pkg_testing
- New
- monitorReport
- ConnectToTCPServer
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
- logManager
- useT
- unzipDirectoryFromReaderWithLimit
- Server
- Codec
- primed
- transferManager
- serve
- testing.B
- EncodeChunk
- time.Duration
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
- TestFastRelayAdmissionAndLegacyFallback
- startConfiguredTestServer
- ConnBlob
- ConnectToTCPServer
- App.tsx
- install.sh
- publish-release
- with
- qrdecode.go
- GetFilesInfoWithExactExclusionsContext
- startTerminal
- Client
- adaptiveTransfer
- main.go
- Decompress
- monitor
- ComparePanel.tsx
- croc-desktop/models.ts
- steps
- hostPAKE
- Decode
- updateCommand
- context.Context
- stop
- install.ps1
- .StartContext
- IntFlag
- commandCategory
- Parse
- warnNonhydratedInstance
- logManager
- tailcatDataTransport
- updateversion_test.go
- mnemonicode_test.go
- NewArgon2
- croc/models.ts
- NewApp
- net/http.Response
- cmdRelay
- newNetstack
- croc-desktop/index.ts
- publish-homebrew
- .Close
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
- remoteIP
- Browser E2E tests
- compressionSummary
- sanitizedError
- relayAdmissionError
- deps/package.json
- croc-desktop
- cli/README.md
- wordlists/README.md
- prepare-sources-tarball.sh
- upload-src-tarball.sh
- summarize/main.go
- describeUnknownElementTypeFrameInDEV
- scripts
- go_pkg_context
- rootLock
- .ServeHTTP

## God Nodes (most connected - your core abstractions)
1. `"node_modules/react-dom/cjs/react-dom.development.js"()` - 919 edges
2. `error()` - 118 edges
3. `Client` - 96 edges
4. `"node_modules/react/cjs/react.development.js"()` - 87 edges
5. `useT()` - 71 edges
6. `Comm` - 70 edges
7. `App` - 61 edges
8. `Service` - 51 edges
9. `Host` - 48 edges
10. `t()` - 44 edges

## Surprising Connections (you probably didn't know these)
- `Layout` --references--> `relay()`  [INFERRED]
  e2e/README.md → third_party/croc/src/cli/cli.go
- `Protocol and trust model` --references--> `relay()`  [INFERRED]
  third_party/croc/src/docs/SSH_SHARING.md → third_party/croc/src/cli/cli.go
- `runQuickBenchmark()` --calls--> `Generate()`  [EXTRACTED]
  benchmark.go → bench/datasets/gen.go
- `prepareCompareSource()` --calls--> `Generate()`  [EXTRACTED]
  compare.go → bench/datasets/gen.go
- `TestReplayLanesOneLaneMatchesSerial()` --calls--> `DefaultConfig()`  [EXTRACTED]
  bench/oracle/lanes_test.go → third_party/croc/src/compress/controller.go

## Import Cycles
- None detected.

## Communities (205 total, 49 thin omitted)

### Community 0 - ""node_modules/react-dom/cjs/react-dom.development.js""
Cohesion: 0.02
Nodes (198): "node_modules/react-dom/cjs/react-dom.development.js"(), accumulateEnterLeaveListenersForEvent(), accumulateEnterLeaveTwoPhaseListeners(), accumulateOrCreateContinuousQueuedReplayableEvent(), accumulateSinglePhaseListeners(), accumulateTwoPhaseListeners(), addEventBubbleListener(), addEventBubbleListenerWithPassiveFlag() (+190 more)

### Community 1 - "service_test.go"
Cohesion: 0.17
Nodes (32): Config, storedFixture, testClock, New(), claimTransfer(), commitTransfer(), createFixture(), createFixtureDownloads() (+24 more)

### Community 2 - "testing.T"
Cohesion: 0.03
Nodes (105): startSink(), TestProxyLimitsWireRate(), benchTempDirs(), TestCancelBenchmarkLeavesNoTempDir(), runRelayWithCapturedConfig(), runRelayWithCapturedMaxRooms(), TestRelayAdmissionLimitConfiguration(), TestRelayHandshakeGuardConfiguration() (+97 more)

### Community 3 - "error"
Cohesion: 0.06
Nodes (99): adoptClassInstance(), applyDerivedStateFromProps(), attemptEarlyBailoutIfNoScheduledUpdate(), bailoutHooks(), bailoutOnAlreadyFinishedWork(), beginWork(), cacheContext(), callComponentWillReceiveProps() (+91 more)

### Community 4 - "captureCommitPhaseError"
Cohesion: 0.04
Nodes (102): appendChild(), appendChildToContainer(), callCallback(), callComponentWillMount(), captureCommitPhaseError(), clearContainer(), commitAttachRef(), commitBeforeMutationEffects_complete() (+94 more)

### Community 5 - "diffHydratedProperties"
Cohesion: 0.06
Nodes (56): assertValidProps(), detachTracker(), diffHydratedProperties(), diffProperties(), finalizeInitialChildren(), getEventListenerSet(), getFiberCurrentPropsFromNode(), getHostProps() (+48 more)

### Community 6 - ""node_modules/react/cjs/react.development.js""
Cohesion: 0.05
Nodes (84): "node_modules/react/cjs/react.development.js"(), act(), checkKeyStringCoercion(), checkPropTypes(), cloneAndReplaceKey(), cloneElement(), cloneElementWithValidation(), Component() (+76 more)

### Community 7 - "mergeLanes"
Cohesion: 0.07
Nodes (48): addFiberToLanesMap(), attemptContinuousHydration$1(), attemptHydrationAtCurrentPriority$1(), attemptSynchronousHydration$1(), batchedUpdates$1(), checkForNestedUpdates(), checkIfSnapshotChanged(), claimNextRetryLane() (+40 more)

### Community 8 - "cli_test.go"
Cohesion: 0.09
Nodes (15): main(), blockingCLIReader, Commands, ExitCoder, installManifest, Serializer, Exit(), NewExitError() (+7 more)

### Community 9 - "updateDehydratedSuspenseComponent"
Cohesion: 0.07
Nodes (39): addSubtreeSuspenseContext(), createCapturedValue(), createFiberFromFragment(), createFiberFromOffscreen(), findFirstSuspended(), findLastContentRow(), getRemainingWorkInPrimaryTree(), getSuspendedCache() (+31 more)

### Community 10 - "croc_test.go"
Cohesion: 0.07
Nodes (68): testRelay, generateReconnectRoom(), GetFilesInfo(), GetFilesInfoContext(), cancelClients(), cancelWhenTransferReady(), createTestFile(), freeConsecutiveTestPorts() (+60 more)

### Community 11 - "Client"
Cohesion: 0.08
Nodes (14): receiveStats, Codec, TestCodecString(), TestChunkFitsDeclaredFileSize(), chunkFits(), decryptLocalProbePayload(), encryptLocalProbePayload(), Client (+6 more)

### Community 12 - "utils.go"
Cohesion: 0.07
Nodes (10): failingReader, zeroReader, compressionSummary, FindOpenPorts(), intSliceSame(), TestFindOpenPorts(), TestValidFileName(), ValidFileName() (+2 more)

### Community 13 - "transferAttemptState"
Cohesion: 0.08
Nodes (13): fakeTailcatListener, stop, tailcatAttemptState, tailcatClientState, tailcatDataBundle, tailcatDataListener, tailcatDialResult, tailcatListenResult (+5 more)

### Community 14 - "time.Time"
Cohesion: 0.12
Nodes (16): createRequest, creationWindow, metadata, state, decodeJSON(), fileHasSize(), PublicConfig, Service (+8 more)

### Community 15 - "Relays"
Cohesion: 0.09
Nodes (31): clearBestPublicRelay(), clearBestPublicRelayOnSendError(), getBestRelayCacheFile(), loadBestPublicRelay(), saveBestPublicRelay(), selectBestPublicRelay(), selectPublicRelay(), TestBestPublicRelayCacheUsesAddressAndCurrentPoolOrder() (+23 more)

### Community 16 - "api.ts"
Cohesion: 0.07
Nodes (46): CandidateState, ChunkRecord, compressionSavingsPct(), CompressionSummary, ConnStats, ControllerConfig, ControllerFacts, Decision (+38 more)

### Community 17 - "react-dom_client.js"
Cohesion: 0.05
Nodes (19): "node_modules/scheduler/cjs/scheduler.development.js"(), advanceTimers(), cancelHostTimeout(), compare(), flushWork(), handleTimeout(), markTaskErrored(), peek() (+11 more)

### Community 18 - ".connectRelayControlContext"
Cohesion: 0.28
Nodes (4): peerDiscoveryResult, receiverRelayAttempt, relayControlResult, discoveredRelayAddresses()

### Community 19 - "commitRootImpl"
Cohesion: 0.04
Nodes (87): cancelCallback$1(), commitMutationEffects(), commitPassiveMountEffects(), commitPassiveMountEffects_begin(), commitPassiveUnmountEffects(), commitRoot(), commitRootImpl(), computeExpirationTime() (+79 more)

### Community 20 - "Send"
Cohesion: 0.06
Nodes (29): FileInfo, fileInfoManifestBatch, fileInfoManifestHeader, fileInfoManifestLimits, filePreparationScratch, incomingFileManifest, SenderInfo, shouldCompressFile() (+21 more)

### Community 21 - "error"
Cohesion: 0.05
Nodes (71): checkAttributeStringCoercion(), checkClassInstance(), checkControlledValueProps(), checkCSSPropertyStringCoercion(), checkDepsAreArrayDev(), checkFormFieldValueStringCoercion(), checkHtmlStringCoercion(), checkKeyStringCoercion() (+63 more)

### Community 22 - "src/cli/cli.go"
Cohesion: 0.21
Nodes (11): benchProgress, overwritePayload, recordedBenchmarks, recordedFinalRow, recordedLitRow, recordedRelayRow, filePrepared, preparationFailure (+3 more)

### Community 23 - "run/main.go"
Cohesion: 0.20
Nodes (13): TestCPUSecondsNilIsZero(), TestCPUSecondsOfBusyChild(), check(), cpuSeconds(), datasetSize(), fileHash(), main(), parseMix() (+5 more)

### Community 24 - ".processExternalIP"
Cohesion: 0.11
Nodes (13): tailcatBundlePath(), formatTransferDirection(), isPublicIP(), peerIP(), preferredPeerIP(), preferredPublicIP(), TestFormatTransferDirection(), TestPeerIP() (+5 more)

### Community 25 - ".AttachLocalTerminal"
Cohesion: 0.36
Nodes (5): detachReader, TestDetachReaderImmediate(), TestDetachReaderImmediateControlC(), TestDetachReaderStopsAtControlBracket(), TestDetachReaderStopsHostAtControlC()

### Community 26 - "Host"
Cohesion: 0.09
Nodes (20): Host, HostConfig, hostDeps, HostEvent, hostTransport, invitation, JoinEvent, JoinState (+12 more)

### Community 27 - "tailcat.go"
Cohesion: 0.05
Nodes (13): DERPMapCache, DERPMapURL, expandForServer, memDERPMapCache, memDERPMapEntry, PrivateKey, PickBestRegion(), PickBestRegion() (+5 more)

### Community 28 - "storeclient/client.go"
Cohesion: 0.12
Nodes (32): Client, createRequest, downloadSession, downloadState, HTTPError, preparedUpload, Progress, uploadFile (+24 more)

### Community 29 - "time.Time"
Cohesion: 0.08
Nodes (15): rawRelayDialResult, sshConnServer, claimResponse, completeResponse, createResponse, claimResponse, completeResponse, createResponse (+7 more)

### Community 30 - "updateWorkInProgressHook"
Cohesion: 0.05
Nodes (56): areHookInputsEqual(), basicStateReducer(), createFunctionComponentUpdateQueue(), enterDisallowedContextReadInDEV(), exitDisallowedContextReadInDEV(), getBitLength(), getLeadingBit(), getStateFromUpdate() (+48 more)

### Community 31 - "Command"
Cohesion: 0.07
Nodes (24): ActionFunc, AfterFunc, Author, BashCompleteFunc, BeforeFunc, Command, CommandCategories, commandCategories (+16 more)

### Community 32 - "README.md"
Cohesion: 0.05
Nodes (37): 1. Correction, 2. Warning, 3. Temporary Ban, 4. Permanent Ban, Attribution, Contributor Covenant Code of Conduct, Enforcement, Enforcement Guidelines (+29 more)

### Community 33 - "net.Conn"
Cohesion: 0.06
Nodes (33): dialResult, connCounter, productionTailcatListener, blockingSSHServer, countingConn, pathTracker, sessionIdentities, sharedOwner (+25 more)

### Community 34 - "webrelay_test.go"
Cohesion: 0.08
Nodes (37): umamiEvent, UmamiReporter, NewUmamiReporter(), siteHostname(), TestUmamiReporterRejectsUnsafeEventPaths(), TestUmamiReporterTracksExplicitAndDefaultPaths(), adsTXT(), Handler() (+29 more)

### Community 35 - ""node_modules/react/cjs/react-jsx-dev-runtime.development.js""
Cohesion: 0.13
Nodes (39): "node_modules/react/cjs/react-jsx-dev-runtime.development.js"(), checkKeyStringCoercion(), checkPropTypes(), defineKeyPropWarningGetter(), defineRefPropWarningGetter(), describeBuiltInComponentFrame(), describeFunctionComponentFrame(), describeNativeComponentFrame() (+31 more)

### Community 36 - "Root"
Cohesion: 0.10
Nodes (17): WindowSize, hasWindowsVolume(), isWindowsDeviceName(), Normalize(), TestNormalizeProducesPortableNFCPaths(), TestNormalizeRejectsSensitiveComponents(), TestNormalizeRejectsUnsafePortablePaths(), validateComponent() (+9 more)

### Community 37 - "DiskUsage"
Cohesion: 0.09
Nodes (12): elapsed(), tick(), DiskUsage, NewDiskUsage(), NewDiskUsage(), NewDiskUsage(), statFSAvailableBytes(), statFSFreeBytes() (+4 more)

### Community 38 - "DurationFlag"
Cohesion: 0.08
Nodes (5): BoolFlag, DurationFlag, StringFlag, flagFromEnvOrFile(), flagNames()

### Community 39 - "locoBackend"
Cohesion: 0.14
Nodes (11): locoBackend, EncodeMeowPing(), ParseMeowPing(), createEngine(), newLocoBackend(), nodePrivateAsDiscoPrivate(), nodePublicAsDiscoPublic(), pfxOf() (+3 more)

### Community 40 - "frontend/package.json"
Cohesion: 0.08
Nodes (32): dependencies, react@^18.3.1, react-dom@^18.3.1, @wailsio/runtime@^3.0.0-alpha2.117, devDependencies, eslint@^10.7.0, @eslint/js@^10.0.1, eslint-plugin-react-hooks@^7.1.1 (+24 more)

### Community 41 - "completeWork"
Cohesion: 0.05
Nodes (66): bubbleProperties(), commitUpdate(), completeDehydratedSuspenseBoundary(), completeWork(), createElement(), createFiberFromHostInstanceForDeletion(), createInstance(), createTextInstance() (+58 more)

### Community 42 - "newTestApp"
Cohesion: 0.10
Nodes (28): TestEmitWiringDeliversEvents(), TestFolderTransfer(), TestHistoryAndLogsClear(), TestIsTransferRunningAndConcurrentSend(), newTestApp(), newTestAppDefault(), newTestAppWithLocal(), TestDeclineTransfer() (+20 more)

### Community 43 - "clientDeps"
Cohesion: 0.06
Nodes (33): Config, authorization, brokerReader, ClientConfig, clientDeps, clientSessionConfig, inputBroker, joinAttemptResult (+25 more)

### Community 44 - "pakekey.go"
Cohesion: 0.21
Nodes (12): Context, Confirm(), confirmationTag(), Derive(), frame(), Keys, Identities(), TestCrossWiredRoomsCannotConfirm() (+4 more)

### Community 45 - "help.go"
Cohesion: 0.11
Nodes (24): helpPrinter, helpPrinterCustom, helpRow, completionColorWriter, loggerWriter, checkShellCompleteFlag(), cliArgContains(), printFlagSuggestions() (+16 more)

### Community 46 - "flag.go"
Cohesion: 0.08
Nodes (19): DocGenerationFlag, RequiredFlag, escapeSingleQuotes(), fishAddFileFlag(), prefixedValues(), flagStringSliceField(), flagValue(), formatDefault() (+11 more)

### Community 47 - "ChildReconciler"
Cohesion: 0.23
Nodes (28): ChildReconciler(), createChild(), deleteChild(), deleteRemainingChildren(), mapRemainingChildren(), placeChild(), placeSingleChild(), reconcileChildFibers2() (+20 more)

### Community 48 - "service.go"
Cohesion: 0.19
Nodes (11): bearer(), capabilityMatches(), methodNotAllowed(), minTime(), remainingDownloadsHeader(), sameOriginRequest(), validID(), valueOrEmpty() (+3 more)

### Community 49 - "vars"
Cohesion: 0.07
Nodes (33): cmds, summary, task, vars, cmds, summary, includes, android (+25 more)

### Community 51 - "compression.ts"
Cohesion: 0.08
Nodes (38): AcceptPayload, DonePayload, OverwritePayload, ProgressPayload, TransferStateName, LiveSpeedChart(), Geo, geometry() (+30 more)

### Community 52 - "steps"
Cohesion: 0.09
Nodes (30): name, runs-on, steps, CROC_TEST_CLI, GOBIN, name, runs-on, steps (+22 more)

### Community 53 - "sharedSSHServer"
Cohesion: 0.08
Nodes (19): testBuffer, testServerEvents, lockedBuffer, sharedSSHServer, sshTestClient, serveTestSSH(), startTestSSH(), TestRunPinnedInteractiveSession() (+11 more)

### Community 54 - "Output"
Cohesion: 0.07
Nodes (41): storeReceipt, formatStoredSendInstructions(), readStoreReceipts(), receiveStored(), removeStoreReceipt(), revokeStored(), saveStoreReceipt(), sendStored() (+33 more)

### Community 55 - "crypt.go"
Cohesion: 0.20
Nodes (15): Decrypt(), DecryptAEAD(), DecryptAEADInPlace(), Encrypt(), EncryptAEAD(), EncryptAEADTo(), New(), NewAESGCM() (+7 more)

### Community 56 - ".startDownload"
Cohesion: 0.11
Nodes (21): OpenRoot(), TestRootAtomicWriteAndRename(), TestRootConcurrentFilesystemMutationCannotEscape(), TestRootRenameReplacesFinalSymlinkNotTarget(), TestRootWriteResistsParentReplacement(), mustReadFile(), TestCustomExpirationFailsAgainstStrictOldServerButDefaultStillWorks(), TestDefaultUploadOmitsDownloadFieldForOlderServers() (+13 more)

### Community 57 - "bigFile"
Cohesion: 0.11
Nodes (27): clearUnfinishedProgress(), HashFile(), HighwayHashFile(), IMOHashFile(), MD5HashFile(), newFileProgress(), SHA256(), benchmarkHashFile() (+19 more)

### Community 58 - "throwException"
Cohesion: 0.08
Nodes (30): attachPingListener(), attachRetryListener(), attachSuspenseRetryListeners(), captureCommitPhaseErrorOnRoot(), createCapturedValueAtFiber(), createClassErrorUpdate(), createRootErrorUpdate(), createUpdate() (+22 more)

### Community 59 - "Context"
Cohesion: 0.04
Nodes (67): historyPath(), logPath(), Context, applyRememberedSendOptions(), assignPublicRelay(), assignPublicRelayForCode(), determinePass(), getClassicConfigFile() (+59 more)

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
Cohesion: 0.20
Nodes (11): inDir(), runBenchVariant(), runQuickBenchmark(), sha256File(), TestInDirRestoresAfterPanic(), TestQuickBenchmarkTextAdaptiveSendsFewerBytes(), prepareCompareSource(), runCompare() (+3 more)

### Community 64 - "app.ts"
Cohesion: 0.05
Nodes (12): $$createType15, $$createType3, $$createType4, $$createType7, $$createType9, GetHistory(), GetLanAddresses(), GetLogs() (+4 more)

### Community 65 - "terminalHub"
Cohesion: 0.11
Nodes (18): attachment, byteRing, memoryPTY, terminalHub, TestHostCloseWaitsForSessionsAndReturnsStableError(), TestStartHostCleansUpTerminalWhenTransportFails(), TestStartHostUsesDefaultAuthorizationTTLAndClosesWorkers(), TestAttachLocalTerminalControlCStopsHost() (+10 more)

### Community 66 - "go_pkg_testing"
Cohesion: 0.24
Nodes (4): entropy(), testError, Entropy(), TestEntropyBounds()

### Community 67 - "New"
Cohesion: 0.07
Nodes (44): New(), assertTimeoutError(), TestReceiveAllowsLargeMessage(), TestReceiveRejectsOversizedMessage(), TestReceiveWithDeadlineClampsMessageBodyRead(), TestReceiveWithDeadlineLimitRejectsCallerLimit(), TestReceiveWithDeadlineRemainsAbsoluteAcrossMessages(), TestReceiveWithDeadlineTimesOutWhileReadingHeader() (+36 more)

### Community 68 - "monitorReport"
Cohesion: 0.09
Nodes (21): CandidateState, chunkStats, fakeSource, monitorEvent, monitorPoller, monitorReport, costs(), formatDecision() (+13 more)

### Community 69 - "ConnectToTCPServer"
Cohesion: 0.13
Nodes (29): TestMain(), TestMain(), freePorts(), startBenchRelays(), startRelays(), TestStartRelaysReportsBusyPort(), waitListening(), serverOptsFunc (+21 more)

### Community 70 - "i18n/index.ts"
Cohesion: 0.10
Nodes (25): AppInfo, AppStrict, Settings, saveTheme, StatusBar(), SunMoon(), availableLanguages, emit() (+17 more)

### Community 71 - "App"
Cohesion: 0.07
Nodes (5): App, protocolFacts, TestPickLanAddresses(), decodeQrText(), pickLanAddresses()

### Community 72 - "utils_test.go"
Cohesion: 0.15
Nodes (20): createTestZipWithModTime(), createZipWithEntries(), forgeCentralDirectoryUncompressedSize(), TestUnzipDirectory(), TestUnzipDirectoryRejectsExpansionBeyondArchiveSize(), TestUnzipDirectoryRejectsPathTraversal(), TestUnzipDirectoryRejectsPortablePathHazards(), TestUnzipDirectoryRejectsSymlinkParentEscape() (+12 more)

### Community 73 - "flag.FlagSet"
Cohesion: 0.08
Nodes (14): Args, iterativeParser, copyFlag(), lookupFlag(), lookupFlagSet(), makeFlagNameVisitor(), normalizeFlags(), lookupBool() (+6 more)

### Community 74 - "FileRow.tsx"
Cohesion: 0.20
Nodes (17): archiveExts, docExts, FileIconKind, fileIconKind(), FilePreview(), FileRow(), FileTypeIcon(), IconGlyph() (+9 more)

### Community 75 - "sim.go"
Cohesion: 0.18
Nodes (29): TestMoreLanesNeverSlowerThanOneOnFastLink(), TestReplayLanesOneLaneMatchesSerial(), TestProfileMeasuresShortEncodes(), BestFixedLanes(), Fixed(), FixedLanes(), Oracle(), Profile() (+21 more)

### Community 76 - "newClient"
Cohesion: 0.09
Nodes (27): TransportMode, TestDesktopKeepsRelayAndLANTransport(), buildCrocOptions(), splitExclude(), TestBuildCrocOptions(), TestBuildCrocOptionsTransferFlags(), TestValidThrottle(), validThrottle() (+19 more)

### Community 77 - "HashFileCtx"
Cohesion: 0.15
Nodes (17): HashFileCtx(), HighwayHashReader(), IMOHashReader(), IMOHashReaderFull(), imoHashV2Offsets(), imoHashV2Reader(), MD5HashReader(), XXHashReader() (+9 more)

### Community 78 - "compress/models.ts"
Cohesion: 0.11
Nodes (14): CandidateState, Codec, CodecHuffman, CodecS2, CodecStored, CodecZstd, CodecZstdBest, $zero (+6 more)

### Community 79 - "NewProgress"
Cohesion: 0.07
Nodes (29): ProgressConfig, formatShellAssignment(), formatSSHJoinCommand(), formatUnixSSHCodeMessage(), TestFormatShellAssignmentEscapesApostrophes(), TestFormatSSHJoinCommand(), TestFormatSSHJoinCommandIncludesCustomRelay(), TestFormatUnixSSHCodeMessage() (+21 more)

### Community 81 - "useT"
Cohesion: 0.14
Nodes (41): formatBytes(), App(), CodecBar(), codecColor(), useCodecLabel(), CodecTimeline(), CompressionPanel(), Stat() (+33 more)

### Community 82 - "unzipDirectoryFromReaderWithLimit"
Cohesion: 0.11
Nodes (18): Kind, CollisionKey(), ForbiddenComponent(), Entry, BenchmarkValidateEntries200K(), FuzzNormalize(), FuzzValidateEntries(), TestValidateEntriesAllowsSharedDirectories() (+10 more)

### Community 83 - "Server"
Cohesion: 0.22
Nodes (6): PingForTest(), WaitForDERPForTest(), Server, mkLogger(), TestHalfClose(), TestTailcat()

### Community 84 - "Codec"
Cohesion: 0.15
Nodes (5): codecStat, controllerFacts, Config, Controller, Stats

### Community 85 - "primed"
Cohesion: 0.11
Nodes (40): DefaultConfig(), NewController(), altRun(), obs(), primed(), TestAlternatingBlocksStayNearOracle(), TestChooseFastLinkStored(), TestChooseIncompressibleStored() (+32 more)

### Community 86 - "transferManager"
Cohesion: 0.09
Nodes (15): AcceptRequest, acceptPayload, fileEntry, transferManager, TestBuildHistoryItem(), TestBuildHistoryItemFileCap(), notify(), TestProxySettingsBelongToTransfer() (+7 more)

### Community 87 - "serve"
Cohesion: 0.12
Nodes (17): ParseExpiration(), TestParseExpiration(), TestParseExpirationRejectsInvalidAndNonPositiveValues(), TestParseExpirationUnlimitedServerValue(), Files(), TestEmbeddedClientContainsEntryPointAndWasm(), determinePass(), parseByteSize() (+9 more)

### Community 88 - "testing.B"
Cohesion: 0.17
Nodes (15): BenchmarkFrameWrite(), benchmarkFrameWriter(), compress(), CompressWithOption(), BenchmarkCompressLevelMinusTwo(), BenchmarkCompressLevelMinusTwoBinary(), BenchmarkCompressLevelNine(), BenchmarkCompressLevelNineBinary() (+7 more)

### Community 89 - "EncodeChunk"
Cohesion: 0.11
Nodes (22): main(), main(), TestProfileWireSizesMatchEncoder(), requestedChunkQueue, TestElapsedResolvesShortWork(), DecodeChunk(), EncodeChunk(), samples() (+14 more)

### Community 90 - "time.Duration"
Cohesion: 0.12
Nodes (14): elapsed(), tick(), capturedRelayConfig, probeResult, lookupDuration(), Elapsed(), Tick(), Elapsed() (+6 more)

### Community 91 - ".updateState"
Cohesion: 0.12
Nodes (14): formatDescription(), normalizeReceiveFilePath(), normalizeReceiveFolder(), validateReceiveMetadata(), validateReceiveSymlinkTarget(), TestNormalizeReceiveFolderAllowsSSHSubstrings(), TestNormalizeReceiveFolderRejectsCaseFoldedSensitiveComponents(), allZero() (+6 more)

### Community 92 - "gen.go"
Cohesion: 0.16
Nodes (18): Generate(), Kind, deflateRatio(), TestAltBlocksAlternate(), TestAltSmallerThanOneBlock(), TestGenerateSizes(), TestKindsHaveExpectedCompressibility(), TestZipStoredIsValidZip() (+10 more)

### Community 93 - "StringSliceFlag"
Cohesion: 0.12
Nodes (4): StringSlice, StringSliceFlag, lookupStringSlice(), NewStringSlice()

### Community 94 - "ChunkRef"
Cohesion: 0.12
Nodes (33): ChunkCipher, manifestSize(), aeadFor(), chunkAAD(), ChunkRefs(), decodeManifest(), derive(), GenerateTransferID() (+25 more)

### Community 95 - "server"
Cohesion: 0.16
Nodes (13): admissionLimiter, roomAdmission, server, newAdmissionLimiter(), pruneAdmissionMap(), pruneAdmissions(), TestAdmissionLimiterEnforcesSourceAndRoomWindows(), TestAdmissionLimiterIsSafeUnderConcurrentJoins() (+5 more)

### Community 96 - "compilerOptions"
Cohesion: 0.12
Nodes (16): compilerOptions, isolatedModules, jsx, lib, module, moduleResolution, noEmit, noFallthroughCasesInSwitch (+8 more)

### Community 97 - ".golangci.yml"
Cohesion: 0.13
Nodes (16): generated, paths, rules, formatters, enable, exclusions, linters, default (+8 more)

### Community 99 - "BenchmarkView.tsx"
Cohesion: 0.12
Nodes (23): BenchResult, HistoryItem, RecordedFinalRow, compareRun(), DATASET_ORDER, finalSpeedups(), groupByKind(), RunComparison (+15 more)

### Community 100 - "buildCrocOptions"
Cohesion: 0.12
Nodes (12): AppInfo, SavedCode, Settings, techniquePreset, defaultSettings(), loadSettings(), saveSettings(), settingsFile() (+4 more)

### Community 101 - "Design — croc GUI"
Cohesion: 0.11
Nodes (17): Compression evidence components (2026-12-03), CTA voice, Design — croc GUI, Exports, Genre, Logo, Macrostructure family, Microinteractions stance (+9 more)

### Community 102 - ".RunContext"
Cohesion: 0.09
Nodes (24): exitError, MultiError, multiError, requiredFlagsErr, HandleAction(), checkRequiredFlags(), HandleExitCoder(), handleMultiError() (+16 more)

### Community 103 - "updateCommand"
Cohesion: 0.09
Nodes (36): releaseVersion, roundTripFunc, transferVersionChecker, versionCheckCache, versionCheckHandle, versionCheckResult, NewApp(), NewContext() (+28 more)

### Community 104 - "SendView.tsx"
Cohesion: 0.20
Nodes (14): Technique, DropZone(), FALLBACK, same(), TechniquePicker(), RingProgress(), etaSeconds(), formatEta() (+6 more)

### Community 105 - "TestFastRelayAdmissionAndLegacyFallback"
Cohesion: 0.13
Nodes (18): fastAdmissionRequest, handshakeResult, RelayCapabilitySet, NewConnection(), TestComm(), decodeFastAdmissionRequest(), NewRelayCapabilitySet(), freeTCPPort() (+10 more)

### Community 106 - "startConfiguredTestServer"
Cohesion: 0.30
Nodes (14): WithHandshakeTimeout(), WithMaxPendingHandshakes(), PingServer(), openPartialHandshake(), startConfiguredTestServer(), startTestServer(), TestEstablishedTransferOutlivesHandshakeDeadline(), TestHandshakeOptions() (+6 more)

### Community 107 - "ConnBlob"
Cohesion: 0.14
Nodes (13): ConnBlob, ConnInfo, NodePublic, wireConnInfo, wireNode, wireRegion, NewClient(), ParseConnBlob() (+5 more)

### Community 108 - "ConnectToTCPServer"
Cohesion: 0.19
Nodes (14): RoomProtocol, WithRoomProtocolCallback(), ConnectToTCPServer(), ConnectToTCPServerControl(), Run(), BenchmarkConnection(), TestDualStackRelayBridgesIPv4AndIPv6(), TestLargeDataTransfer() (+6 more)

### Community 109 - "App.tsx"
Cohesion: 0.10
Nodes (28): App, BenchProgress, copyToClipboard(), LogEntry, onEvent(), RelayState, Tab, TabIcon() (+20 more)

### Community 110 - "install.sh"
Cohesion: 0.41
Nodes (12): curl_gh(), detect_platform(), download_asset(), error(), get_latest_version(), info(), install_linux_appimage(), install_macos_dmg() (+4 more)

### Community 111 - "publish-release"
Cohesion: 0.17
Nodes (12): env, APP_VERSION, jobs, publish-release, name, permissions, contents, if (+4 more)

### Community 112 - "with"
Cohesion: 0.15
Nodes (13): with, body, cache, cache-dependency-path, fail_on_unmatched_files, fetch-depth, files, generate_release_notes (+5 more)

### Community 114 - "GetFilesInfoWithExactExclusionsContext"
Cohesion: 0.09
Nodes (23): exactPathExcluded(), GetFilesInfoWithExactExclusions(), GetFilesInfoWithExactExclusionsContext(), gitWalk(), isChild(), isEmptyFolder(), TestGetFilesInfoExactFileExclusion(), TestIsChild() (+15 more)

### Community 115 - "startTerminal"
Cohesion: 0.26
Nodes (7): terminalProcess, fmtError(), loginShell(), newTerminalProcess(), signalProcessGroup(), startTerminal(), terminalCommand()

### Community 116 - "Client"
Cohesion: 0.26
Nodes (3): Client, PingResult, nodeHasAddr()

### Community 117 - "adaptiveTransfer"
Cohesion: 0.11
Nodes (33): adaptiveTransfer(), mixedContent(), TestAdaptiveTransferHashMatches(), TestEmptyAndTinyFile(), TestLegacyPeerUsesHuffman(), TestNoCompressDisablesAdaptive(), TestNoZstdBestWithoutV2(), TestZstdBestNegotiatedBetweenNewPeers() (+25 more)

### Community 118 - "main.go"
Cohesion: 0.19
Nodes (5): modifyOptionsForPlatform(), modifyOptionsForPlatform(), modifyOptionsForPlatform(), isMobileGOOS(), main()

### Community 119 - "Decompress"
Cohesion: 0.22
Nodes (13): Compress(), Decompress(), decompress(), DecompressTo(), BenchmarkTransferChunkDecompression(), TestCompress(), TestDecompressAllowsEmptyOutputAtZeroLimit(), TestDecompressRejectsMalformedInput() (+5 more)

### Community 120 - "monitor"
Cohesion: 0.24
Nodes (4): monitor, ChunkRecord, Stage, newMonitor()

### Community 121 - "ComparePanel.tsx"
Cohesion: 0.27
Nodes (7): CompareResult, TechniquePreset, RankedRun, rankRuns(), KINDS, Phase, RATES

### Community 122 - "croc-desktop/models.ts"
Cohesion: 0.05
Nodes (25): GetProtocolFacts(), GetRelayState(), controllerFacts, $$createType1, $$createType10, $$createType12, $$createType14, $$createType16 (+17 more)

### Community 123 - "steps"
Cohesion: 0.27
Nodes (11): steps, EXTRA_TAGS, GH_TOKEN, steps, steps, env, if, name (+3 more)

### Community 124 - "hostPAKE"
Cohesion: 0.11
Nodes (33): authorizationRequest, Transport, SSHComponents, ParseSSH(), TestParseSSHRejectsOtherCodeShapes(), TestChunkedFileInfoCapabilityNegotiatesThroughPAKE(), Init(), requestOffer() (+25 more)

### Community 125 - "Decode"
Cohesion: 0.09
Nodes (26): firstFrameObserver, assertManifestCleared(), encryptedManifestRoundTrip(), manifestTestBatch(), manifestTestClient(), manifestTestHeader(), TestChunkedFileInfoEmptyManifest(), TestChunkedFileInfoRejectsInvalidSequencesAndLimits() (+18 more)

### Community 126 - "updateCommand"
Cohesion: 0.13
Nodes (24): updateRoundTripper, applyStandaloneUpdate(), applyStandaloneUpdateWithAssetName(), downloadUpdate(), executableInvocationUsesSymlink(), extractUpdateBinary(), installManifestPath(), newUpdateHTTPClient() (+16 more)

### Community 127 - "context.Context"
Cohesion: 0.05
Nodes (37): proxySettings, fakeTailcatTransport, preparingTailcatTransport, productionTailcatDataTransport, tailcatPreparingTransport, unavailableTestDataTransport, Prepared, HandshakeError() (+29 more)

### Community 129 - "install.ps1"
Cohesion: 0.56
Nodes (9): Download-Msi(), Get-AssetName(), Get-GhHeaders(), Get-LatestVersion(), Install-Msi(), Main(), Write-Err(), Write-Info() (+1 more)

### Community 130 - ".StartContext"
Cohesion: 0.22
Nodes (6): EncodeMeowed(), IsMeowedPacket(), IsMeowPacket(), Croc-local changes, Tailcat upstream snapshot, Updating

### Community 133 - "commandCategory"
Cohesion: 0.22
Nodes (3): CommandsByName, FlagsByName, lexicographicLess()

### Community 134 - "Parse"
Cohesion: 0.11
Nodes (27): Components, Format, effWordSequence(), Generate(), generate(), GenerateSSH(), generateWords(), isLowercaseListWord() (+19 more)

### Community 135 - "warnNonhydratedInstance"
Cohesion: 0.33
Nodes (9): didNotFindHydratableInstance(), didNotFindHydratableInstanceWithinContainer(), didNotFindHydratableInstanceWithinSuspenseInstance(), didNotFindHydratableTextInstance(), didNotFindHydratableTextInstanceWithinContainer(), didNotFindHydratableTextInstanceWithinSuspenseInstance(), warnForInsertedHydratedElement(), warnForInsertedHydratedText() (+1 more)

### Community 136 - "logManager"
Cohesion: 0.12
Nodes (7): waitForPort(), relayManager, relayState, newRelayManager(), TestRelayPasswordDefault(), TestRelayStartStop(), Ignore()

### Community 138 - "updateversion_test.go"
Cohesion: 0.33
Nodes (8): main(), normalizeVersion(), run(), stampVersion(), assertFileContents(), TestNormalizeVersion(), TestStampVersion(), TestStampVersionRejectsUnexpectedFiles()

### Community 139 - "mnemonicode_test.go"
Cohesion: 0.39
Nodes (7): EncodeWordList(), TestEncodeWordList(), TestEncodeWordListBoundaryValues(), TestEncodeWordListCapacityHandling(), TestEncodeWordListConsistency(), TestWordsRequired(), WordsRequired()

### Community 140 - "NewArgon2"
Cohesion: 0.43
Nodes (7): DecryptChaCha(), EncryptChaCha(), NewArgon2(), BenchmarkDecryptChaCha(), BenchmarkEncryptChaCha(), BenchmarkNewArgon2(), TestEncryptionChaCha()

### Community 141 - "croc/models.ts"
Cohesion: 0.19
Nodes (4): ConnStats, SecurityInfo, Stage, Technique

### Community 142 - "NewApp"
Cohesion: 0.05
Nodes (49): TestGetDefaultDownloadDir(), TestGetFileDataURLTooLarge(), TestGetQrPng(), TestNormalizeCodeViaApp(), TestPathsIsDir(), TestSaveSettingsInvalidThrottle(), NewApp(), TestGetLogsEmpty() (+41 more)

### Community 144 - "cmdRelay"
Cohesion: 0.50
Nodes (8): baseOptions(), cmdRecv(), cmdRelay(), cmdSend(), fatal(), main(), transferFlags(), usage()

### Community 146 - "croc-desktop/index.ts"
Cohesion: 0.20
Nodes (3): AppInfo, SavedCode, Settings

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
Cohesion: 0.16
Nodes (6): benchState, historyFile, historyItem, historyManager, startupTiming, roomMap

### Community 158 - ".prettierrc.json"
Cohesion: 0.40
Nodes (4): printWidth, semi, singleQuote, trailingComma

### Community 159 - "on"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, tags

### Community 164 - "Testing"
Cohesion: 0.50
Nodes (3): Local Reconnect Interruptions, Testing, Transfer Update Checks

### Community 172 - "remoteIP"
Cohesion: 0.40
Nodes (4): canonicalSource(), TestCanonicalSourceCoalescesIPv4MappedAddresses(), localIPsFromAddrs(), TestLocalIPsFromAddrsIncludesRoutableIPv4AndIPv6()

### Community 174 - "Browser E2E tests"
Cohesion: 0.50
Nodes (3): Browser E2E tests, Layout, Run

### Community 201 - "summarize/main.go"
Cohesion: 0.22
Nodes (14): fail(), literatureRows(), main(), num(), parseTable(), relayRuns(), TestLiteratureRows(), TestLiteratureRowsEmptyCSV() (+6 more)

### Community 202 - "describeUnknownElementTypeFrameInDEV"
Cohesion: 0.25
Nodes (11): describeBuiltInComponentFrame(), describeClassComponentFrame(), describeFiber(), describeFunctionComponentFrame(), describeNativeComponentFrame(), describeUnknownElementTypeFrameInDEV(), disabledLog(), disableLogs() (+3 more)

### Community 205 - "scripts"
Cohesion: 0.20
Nodes (10): scripts, build, build:dev, dev, format, format:check, lint, preview (+2 more)

### Community 208 - "go_pkg_context"
Cohesion: 0.09
Nodes (20): proxyContextKey, Chunk, incompatiblePakeVersionError, RemoteFileRequest, SimpleMessage, TransferOptions, umamiPayload, umamiRequest (+12 more)

### Community 211 - "rootLock"
Cohesion: 0.47
Nodes (4): rootLock, acquireRootLock(), errorsNewStoreLocked(), acquireRootLock()

### Community 213 - ".ServeHTTP"
Cohesion: 0.67
Nodes (3): requestsCurlInstaller(), requestsInstaller(), requestsWgetInstaller()

## Knowledge Gaps
- **8 isolated node(s):** `$zero`, `CodecStored`, `CodecHuffman`, `CodecS2`, `CodecZstd` (+3 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 860 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **49 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `"node_modules/react-dom/cjs/react-dom.development.js"()` connect `"node_modules/react-dom/cjs/react-dom.development.js"` to `error`, `captureCommitPhaseError`, `diffHydratedProperties`, `mergeLanes`, `warnNonhydratedInstance`, `updateDehydratedSuspenseComponent`, `completeWork`, `describeUnknownElementTypeFrameInDEV`, `ChildReconciler`, `react-dom_client.js`, `commitRootImpl`, `error`, `throwException`, `updateWorkInProgressHook`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Are the 21 inferred relationships involving `"node_modules/react-dom/cjs/react-dom.development.js"()` (e.g. with `attemptContinuousHydration$1()` and `attemptHydrationAtCurrentPriority$1()`) actually correct?**
  _`"node_modules/react-dom/cjs/react-dom.development.js"()` has 21 INFERRED edges - model-reasoned connections that need verification._
- **What connects `$zero`, `CodecStored`, `CodecHuffman` to the rest of the system?**
  _8 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `"node_modules/react-dom/cjs/react-dom.development.js"` be split into smaller, more focused modules?**
  _Cohesion score 0.016345778817856257 - nodes in this community are weakly interconnected._
- **Why does `Decision` connect `monitorReport` to `.decide`, `go_pkg_testing`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.03046036690896504 - nodes in this community are weakly interconnected._
- **Why does `Client` connect `Client` to `stop`, `transferAttemptState`, `.connectRelayControlContext`, `Send`, `.processExternalIP`, `time.Time`, `historyManager`, `Root`, `pakekey.go`, `Output`, `crypt.go`, `Context`, `proxy.go`, `newClient`, `go_pkg_context`, `Codec`, `transferManager`, `EncodeChunk`, `time.Duration`, `.updateState`, `monitor`, `context.Context`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._